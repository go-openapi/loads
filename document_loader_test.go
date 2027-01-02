// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loads

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/swag/loading"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const (
	// splitSpec has a $ref to a recursive schema in another file: Expanded leaves a $ref to this file.
	splitSpec = `{"swagger": "2.0", "info": {"title": "split", "version": "1.0.0"}, "paths": {},
		"definitions": {"Node": {"$ref": "models.json#/definitions/Node"}}}`
	splitModels = `{"definitions": {"Node": {"type": "object", "properties": {"next": {"$ref": "#/definitions/Node"}}}}}`
)

// loadSplitSpec loads splitSpec and splitModels from memory.
func loadSplitSpec(pth string, _ ...loading.Option) (json.RawMessage, error) {
	files := fstest.MapFS{"swagger.json": {Data: []byte(splitSpec)}, "models.json": {Data: []byte(splitModels)}}

	return files.ReadFile(filepath.Base(pth))
}

// The $ref that remains after the first expansion needs the loader of the original document.
func TestDocument_ExpandedKeepsLoader(t *testing.T) {
	t.Parallel()

	doc, err := Spec("swagger.json", WithDocLoader(loadSplitSpec))
	require.NoError(t, err)
	expanded, err := doc.Expanded()
	require.NoError(t, err)

	_, err = expanded.Expanded()
	require.NoError(t, err)
}

func TestDocument_Loader(t *testing.T) {
	t.Parallel()

	t.Run("with a custom loader", func(t *testing.T) {
		t.Parallel()

		doc, err := Spec("swagger.json", WithDocLoader(loadSplitSpec))
		require.NoError(t, err)

		expanded, err := doc.Expanded()
		require.NoError(t, err)
		embedded, err := Embedded(json.RawMessage(splitSpec), json.RawMessage(splitSpec), WithDocLoader(loadSplitSpec))
		require.NoError(t, err)

		for name, d := range map[string]*Document{
			"Spec": doc, "Expanded": expanded, "Pristine": doc.Pristine(), "ResetDefinitions": doc.ResetDefinitions(), "Embedded": embedded,
		} {
			b, err := d.Loader()("models.json")
			require.NoError(t, err, name)
			assert.JSONEqT(t, splitModels, string(b), name)
		}
	})

	t.Run("with loading options", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		root := filepath.Join(dir, "root")
		require.NoError(t, os.Mkdir(root, 0o700))
		outside := filepath.Join(dir, "outside.json")
		inside := filepath.Join(root, "models.json")
		specPath := filepath.Join(root, "swagger.json")
		for pth, content := range map[string]string{outside: splitModels, inside: splitModels, specPath: splitSpec} {
			require.NoError(t, os.WriteFile(pth, []byte(content), 0o600))
		}

		doc, err := Spec(specPath, WithLoadingOptions(loading.WithRoot(root)))
		require.NoError(t, err)
		expanded, err := doc.Expanded()
		require.NoError(t, err)

		for name, d := range map[string]*Document{"Spec": doc, "Expanded": expanded, "Pristine": doc.Pristine()} {
			_, err = d.Loader()(inside)
			require.NoError(t, err, name)

			_, err = d.Loader()(outside)
			require.Error(t, err, name)

			// the options of the document win over those of the call
			_, err = d.Loader()(outside, loading.WithRoot(dir))
			require.Error(t, err, name)
		}
	})

	t.Run("without a loader", func(t *testing.T) {
		t.Parallel()

		load := new(Document).Loader()
		require.NotNil(t, load)
		_, err := load(optionFixture)
		require.NoError(t, err)
		_, err = load("missing.json")
		require.ErrorIs(t, err, fs.ErrNotExist)
	})
}

// The same options may be used with several documents: each one keeps its own location and loader.
func TestDocument_ExpandedSharedOptions(t *testing.T) {
	t.Parallel()

	writeSpec := func(root string) string {
		specPath := filepath.Join(root, "swagger.json")
		require.NoError(t, os.WriteFile(specPath, []byte(strings.ReplaceAll(splitSpec, "models.json", "../models.json")), 0o600))

		return specPath
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "models.json"), []byte(splitModels), 0o600))
	openRoot, confinedRoot := filepath.Join(dir, "open"), filepath.Join(dir, "confined")
	require.NoError(t, os.Mkdir(openRoot, 0o700))
	require.NoError(t, os.Mkdir(confinedRoot, 0o700))

	open, err := Spec(writeSpec(openRoot))
	require.NoError(t, err)
	confined, err := Spec(writeSpec(confinedRoot), WithLoadingOptions(loading.WithRoot(confinedRoot)))
	require.NoError(t, err)

	shared := new(spec.ExpandOptions)
	_, err = open.Expanded(shared)
	require.NoError(t, err)
	assert.Empty(t, shared.RelativeBase)
	assert.Nil(t, shared.PathLoader)

	// the $ref leads out of the root
	_, err = confined.Expanded(shared)
	require.Error(t, err)
}
