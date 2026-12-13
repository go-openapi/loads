// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loads

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/swag/loading"
	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const (
	yamlHeader   = "swagger: '2.0'\ninfo: {title: test, version: '1.0'}\npaths: {}\n"
	repeatedKey  = yamlHeader + "host: first.example.com\nhost: second.example.com\n"
	laxIndented  = yamlHeader + "host: \"example.com\n\"\n"
	repeatedName = `mapping key "host" already defined at [4:1]`
)

func withYAML(opts ...yamlutils.Option) LoaderOption {
	return WithLoadingOptions(loading.WithYAMLOptions(opts...))
}

func TestYAMLOptions(t *testing.T) {
	load := map[string]func(*testing.T, string, ...LoaderOption) (*Document, error){
		"Spec, with a YAML extension": func(t *testing.T, src string, opts ...LoaderOption) (*Document, error) {
			return Spec(writeFile(t, t.TempDir(), "spec.yaml", src), opts...)
		},
		"Spec, with another extension": func(t *testing.T, src string, opts ...LoaderOption) (*Document, error) {
			return Spec(writeFile(t, t.TempDir(), "spec.txt", src), opts...)
		},
		"JSONSpec": func(t *testing.T, src string, opts ...LoaderOption) (*Document, error) {
			return JSONSpec(writeFile(t, t.TempDir(), "spec.yaml", src), opts...)
		},
		"Analyzed": func(_ *testing.T, src string, opts ...LoaderOption) (*Document, error) {
			return Analyzed(json.RawMessage(src), "", opts...)
		},
	}

	for name, spec := range load {
		t.Run(name, func(t *testing.T) {
			t.Run("should reject a repeated key", func(t *testing.T) {
				_, err := spec(t, repeatedKey)
				require.ErrorIs(t, err, ErrLoads)
				require.ErrorIs(t, err, yamlutils.ErrYAML)
				assert.StringContainsT(t, err.Error(), repeatedName)
			})

			t.Run("should keep the first value of a repeated key", func(t *testing.T) {
				doc, err := spec(t, repeatedKey, withYAML(yamlutils.WithAllowDuplicateKeys()))
				require.NoError(t, err)
				assert.EqualT(t, "first.example.com", doc.Host())
			})

			t.Run("should apply strict parsing", func(t *testing.T) {
				_, err := spec(t, laxIndented)
				require.NoError(t, err)

				_, err = spec(t, laxIndented, withYAML(yamlutils.WithStrict()))
				require.ErrorIs(t, err, yamlutils.ErrYAML)
			})
		})
	}
}

func TestAnalyzedBlanks(t *testing.T) {
	const (
		bom      = "\uFEFF"
		jsonSpec = `{"swagger":"2.0","info":{"title":"test","version":"1.0"},"paths":{}}`
	)

	for name, src := range map[string]string{
		"JSON between blanks":                "\n\t" + jsonSpec + " \n",
		"JSON with a byte order mark":        bom + jsonSpec,
		"YAML with a byte order mark":        bom + yamlHeader,
		"YAML with an indented root mapping": "  swagger: '2.0'\n  info: {title: test, version: '1.0'}\n  paths: {}\n",
	} {
		t.Run("should load "+name, func(t *testing.T) {
			doc, err := Analyzed(json.RawMessage(src), "")
			require.NoError(t, err)
			assert.EqualT(t, "2.0", doc.Version())
		})
	}

	t.Run("should count leading blank lines in error positions", func(t *testing.T) {
		_, err := Analyzed(json.RawMessage("\n\n"+repeatedKey), "")
		require.ErrorIs(t, err, yamlutils.ErrYAML)
		assert.StringContainsT(t, err.Error(), `[7:1] mapping key "host" already defined at [6:1]`)
	})
}

func TestYAMLOptionsInRef(t *testing.T) {
	const root = yamlHeader + "definitions: {a: {$ref: 'other.yaml#/a'}}\n"
	dir := t.TempDir()
	pth := writeFile(t, dir, "spec.yaml", root)
	writeFile(t, dir, "other.yaml", "a:\n  type: string\n  type: integer\n")

	t.Run("should reject a repeated key, and give its position", func(t *testing.T) {
		doc, err := Spec(pth)
		require.NoError(t, err)

		_, err = doc.Expanded()
		require.ErrorIs(t, err, yamlutils.ErrYAML)
		assert.StringContainsT(t, err.Error(), `mapping key "type" already defined at [2:3]`)
	})

	t.Run("should keep the first value of a repeated key", func(t *testing.T) {
		doc, err := Spec(pth, withYAML(yamlutils.WithAllowDuplicateKeys()))
		require.NoError(t, err)

		expanded, err := doc.Expanded()
		require.NoError(t, err)
		assert.TrueT(t, expanded.Spec().Definitions["a"].Type.Contains("string"))
	})
}

func TestYAMLFallback(t *testing.T) {
	t.Run("should still load JSON that the YAML loader rejects", func(t *testing.T) {
		const src = `{"swagger":"2.0","info":{"title":"test","version":"1.0"},"paths":{},"host":"a","host":"b"}`

		_, err := Spec(writeFile(t, t.TempDir(), "spec.yaml", src))
		require.NoError(t, err)
	})
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	pth := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(pth, []byte(content), 0o600))

	return pth
}
