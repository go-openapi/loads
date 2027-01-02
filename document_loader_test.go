// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loads

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/go-openapi/swag/loading"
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
