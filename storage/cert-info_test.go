package storage

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseCertificatesInfoKeyInventory(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	ec384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	issue := func(sn int64, name string, ca bool, key crypto.Signer, issuer *x509.Certificate, signer crypto.Signer) (*x509.Certificate, []byte) {
		tmpl := &x509.Certificate{SerialNumber: big.NewInt(sn), Subject: pkix.Name{CommonName: name}, IsCA: ca, BasicConstraintsValid: true}
		if issuer == nil {
			issuer = tmpl
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, issuer, key.Public(), signer)
		require.NoError(t, err)
		cert, err := x509.ParseCertificate(der)
		require.NoError(t, err)
		return cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	}
	root, rootPEM := issue(1, "root", true, rsaKey, nil, rsaKey)
	ca, caPEM := issue(2, "issuing", true, ec, root, rsaKey)
	_, otherCA := issue(3, "issuing", true, ec384, root, rsaKey)
	_, leaf := issue(4, "leaf", false, rsaKey, ca, ec)
	private := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaKey)})
	info, err := ParseCertificatesInfo(bytes.Join([][]byte{caPEM, private, leaf, otherCA, caPEM, rootPEM}, nil))
	require.NoError(t, err)
	require.Equal(t, "ECDSA-SHA256", info.Algorithm)
	require.Equal(t, "RSA", info.KeyInventory.PublicKeyAlgorithm)
	require.Empty(t, info.KeyInventory.PublicKeyCurve)
	cas := info.KeyInventory.BundledCACertificates
	require.Len(t, cas, 3)
	require.Equal(t, "CN=issuing", cas[0].Subject)
	require.Equal(t, "SHA256-RSA", cas[0].SignatureAlgorithm)
	require.Equal(t, "ECDSA", cas[0].PublicKeyAlgorithm)
	require.Equal(t, "P-256", cas[0].PublicKeyCurve)
	require.Equal(t, "1.2.840.10045.3.1.7", cas[0].PublicKeyCurveOID)
	require.Equal(t, strings.ReplaceAll(fmt.Sprintf("% X", sha256.Sum256(ca.Raw)), " ", ":"), cas[0].Sha256FingerPrint)
	require.Equal(t, "P-384", cas[1].PublicKeyCurve)
	require.Equal(t, "1.3.132.0.34", cas[1].PublicKeyCurveOID)
	require.Equal(t, "RSA", cas[2].PublicKeyAlgorithm)
	info, err = ParseCertificatesInfo(rootPEM)
	require.NoError(t, err)
	require.Empty(t, info.KeyInventory.PublicKeyAlgorithm)
	require.NotEmpty(t, info.Algorithm)
	require.Len(t, info.KeyInventory.BundledCACertificates, 1)
	_, leaf = issue(5, "leaf", false, ec, root, rsaKey)
	info, err = ParseCertificatesInfo(leaf)
	require.NoError(t, err)
	require.Equal(t, "SHA256-RSA", info.Algorithm)
	require.Equal(t, "P-256", info.KeyInventory.PublicKeyCurve)
	require.NotNil(t, info.KeyInventory.BundledCACertificates)
	require.Empty(t, info.KeyInventory.BundledCACertificates)
	_, err = ParseCertificatesInfo(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{0}}))
	require.Error(t, err)
}
