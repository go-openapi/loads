// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package fmts

import (
	"github.com/go-openapi/swag/loading"
	"github.com/go-openapi/swag/yamlutils"
)

var (
	// YAMLMatcher matches yaml.
	YAMLMatcher = loading.YAMLMatcher
	// YAMLToJSON converts YAML unmarshaled data into json compatible data.
	//
	// Deprecated: use [yamlutils.BytesToJSON] instead.
	YAMLToJSON = yamlutils.YAMLToJSON //nolint:staticcheck // exported until the next breaking release
	// BytesToYAMLDoc converts a YAML document to a [encoding/json.RawMessage], to pass to [YAMLToJSON].
	//
	// Deprecated: use [yamlutils.BytesToJSON] instead.
	BytesToYAMLDoc = yamlutils.BytesToYAMLDoc //nolint:staticcheck // exported until the next breaking release
	// YAMLDoc loads a yaml document from either http or a file and converts it to json.
	YAMLDoc = loading.YAMLDoc
	// YAMLData loads a yaml document from either http or a file.
	//
	// Deprecated: use [YAMLDoc] instead.
	YAMLData = loading.YAMLData //nolint:staticcheck // exported until the next breaking release
)
