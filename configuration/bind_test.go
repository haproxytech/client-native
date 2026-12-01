package configuration

import (
	"testing"

	"github.com/haproxytech/client-native/v6/config-parser/params"
	"github.com/haproxytech/client-native/v6/config-parser/types"
	"github.com/haproxytech/client-native/v6/configuration/options"
	"github.com/haproxytech/client-native/v6/models"

	"github.com/stretchr/testify/require"
)

// An abstract namespace bind (abns@) has no port: it must be parsed instead of
// being dropped by ParseBinds, which silently skips binds whose address fails
// to parse. Regression test for the absn@/abns@ prefix mix-up.
func TestParseBindAbstractNamespace(t *testing.T) {
	b := ParseBind(types.Bind{
		Path: "abns@haproxy-8080-https",
		Params: []params.BindOption{
			&params.BindOptionValue{Name: "name", Value: "internal"},
			&params.BindOptionWord{Name: "accept-proxy"},
		},
	})

	require.NotNil(t, b)
	require.Equal(t, "abns@haproxy-8080-https", b.Address)
	require.Equal(t, "internal", b.Name)
	require.True(t, b.AcceptProxy)
	require.Nil(t, b.Port)
	require.Nil(t, b.PortRangeEnd)
}

// The address produced by SerializeBind must survive a ParseBind round trip
// unchanged, so a bind created without a port can be read back with GetBinds.
func TestSerializeParseBindAbstractNamespaceRoundTrip(t *testing.T) {
	in := models.Bind{
		Address: "abns@haproxy-8080-http",
		BindParams: models.BindParams{
			Name:        "internal",
			AcceptProxy: true,
		},
	}

	serialized := SerializeBind(in, &options.ConfigurationOptions{})
	require.Equal(t, "abns@haproxy-8080-http", serialized.Path)

	out := ParseBind(serialized)
	require.NotNil(t, out)
	require.Equal(t, in.Address, out.Address)
	require.Equal(t, in.Name, out.Name)
	require.True(t, out.AcceptProxy)
	require.Nil(t, out.Port)
}
