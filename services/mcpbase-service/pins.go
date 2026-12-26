//go:build tools

// Package tools pins modules that must stay in go.mod even though no
// shipped code imports them: without cloud.google.com/go@v0.115.1 and
// google.golang.org/genproto, MVS drops them and triggers ambiguous-import
// errors between genproto and genproto/googleapis/*.
package tools

import (
	_ "cloud.google.com/go"
	_ "google.golang.org/genproto/protobuf/field_mask"
)
