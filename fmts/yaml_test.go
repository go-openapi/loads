// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package fmts

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/go-openapi/swag/loading"
	"github.com/go-openapi/swag/yamlutils"
	_ "github.com/go-openapi/testify/enable/go-yaml/v2" // enable YAMLEq in testify
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

//go:embed testdata/petstore.yaml
var yamlPetStore []byte

//go:embed testdata/with-y-key.yaml
var withYKey []byte

//go:embed testdata/with-quoted-y-key.yaml
var withQuotedYKey []byte

func TestLoadHTTPBytes(t *testing.T) {
	_, err := loading.LoadFromFileOrHTTP("httx://12394:abd")
	require.Error(t, err)

	serv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.WriteHeader(http.StatusNotFound)
	}))
	defer serv.Close()

	_, err = loading.LoadFromFileOrHTTP(serv.URL)
	require.Error(t, err)

	ts2 := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write([]byte("the content"))
	}))
	defer ts2.Close()

	d, err := loading.LoadFromFileOrHTTP(ts2.URL)
	require.NoError(t, err)
	assert.Equal(t, []byte("the content"), d)
}

func TestYAMLDoc(t *testing.T) {
	const (
		object = `---
1: the int key value
name: a string value
'y': some value
`
		quoted   = "description: 'object created'\n"
		sequence = "- name: hello\n"
	)
	fsys := fstest.MapFS{
		"object.yaml":   {Data: []byte(object)},
		"quoted.yaml":   {Data: []byte(quoted)},
		"sequence.yaml": {Data: []byte(sequence)},
	}

	t.Run("converts a YAML object to JSON, in the same order", func(t *testing.T) {
		d, err := YAMLDoc("object.yaml", loading.WithFS(fsys))
		require.NoError(t, err)
		assert.JSONEqOrdered(t,
			`{"1":"the int key value","name":"a string value","y":"some value"}`,
			string(d),
		)
	})

	t.Run("converts a quoted string", func(t *testing.T) {
		d, err := YAMLDoc("quoted.yaml", loading.WithFS(fsys))
		require.NoError(t, err)
		assert.JSONEqOrdered(t, `{"description":"object created"}`, string(d))
	})

	t.Run("rejects a document that is not an object", func(t *testing.T) {
		_, err := YAMLDoc("sequence.yaml", loading.WithFS(fsys))
		require.ErrorIs(t, err, yamlutils.ErrYAML)
	})
}

func TestLoadStrategy(t *testing.T) {
	loader := func(_ string) ([]byte, error) {
		return yamlPetStore, nil
	}
	remLoader := func(_ string) ([]byte, error) {
		return []byte("not it"), nil
	}

	ld := loading.LoadStrategy("blah", loader, remLoader)
	b, _ := ld("")
	assert.YAMLEqOrderedBytes(t, yamlPetStore, b)

	serv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write(yamlPetStore)
	}))
	defer serv.Close()

	s, err := YAMLDoc(serv.URL)
	require.NoError(t, err)
	assert.NotNil(t, s)

	ts2 := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.WriteHeader(http.StatusNotFound)
		_, _ = rw.Write([]byte("\n"))
	}))
	defer ts2.Close()
	_, err = YAMLDoc(ts2.URL)
	require.Error(t, err)
}

func TestWithYKey(t *testing.T) {
	fsys := fstest.MapFS{
		"with-y-key.yaml":        {Data: withYKey},
		"with-quoted-y-key.yaml": {Data: withQuotedYKey},
	}

	for _, name := range []string{"with-y-key.yaml", "with-quoted-y-key.yaml"} {
		t.Run("y is read as a string key in "+name, func(t *testing.T) {
			jsond, err := YAMLDoc(name, loading.WithFS(fsys))
			require.NoError(t, err)

			var yt struct {
				Definitions struct {
					Viewbox struct {
						Properties struct {
							Y struct {
								Type string `json:"type"`
							} `json:"y"`
						} `json:"properties"`
					} `json:"viewbox"`
				} `json:"definitions"`
			}
			require.NoError(t, json.Unmarshal(jsond, &yt))

			assert.EqualT(t, "integer", yt.Definitions.Viewbox.Properties.Y.Type)
		})
	}
}
