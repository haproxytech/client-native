package configuration

import (
	"testing"

	"github.com/haproxytech/client-native/v35/config-parser/params"
	"github.com/haproxytech/client-native/v35/config-parser/types"
	"github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"

	"github.com/stretchr/testify/require"
)

func TestParseBindParamsMultipleCrtList(t *testing.T) {
	bindOptions := []params.BindOption{
		&params.BindOptionValue{Name: "crt-list", Value: "list1.txt"},
		&params.BindOptionValue{Name: "crt-list", Value: "list2.txt"},
	}

	b, _ := parseBindParams(bindOptions)

	require.Equal(t, "list1.txt:list2.txt", b.CrtList)
}

func TestSerializeBindParamsMultipleCrtList(t *testing.T) {
	b := models.BindParams{CrtList: "list1.txt:list2.txt"}

	bindOptions := serializeBindParams(b, "", "", &options.ConfigurationOptions{})

	var crtLists []string
	for _, o := range bindOptions {
		if v, ok := o.(*params.BindOptionValue); ok && v.Name == "crt-list" {
			crtLists = append(crtLists, v.Value)
		}
	}
	require.Equal(t, []string{"list1.txt", "list2.txt"}, crtLists)
}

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
		Address:    "abns@haproxy-8080-http",
		Name:       "internal",
		BindParams: models.BindParams{AcceptProxy: true},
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
