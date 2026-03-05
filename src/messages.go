//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

// Package messages provides metadata for hook message
// templates.
//
// The embedded registry.yaml maps each hook+variant
// pair to a category or description. The registry
// is parsed once via sync.Once or cached for the
// lifetime of the process.
//
// # Registry Access
//
// Registry returns the full list of HookMessageInfo
// entries parsed from the embedded YAML file.
//
//	for _, info := range messages.Registry() {
//	    fmt.Println(info.Hook, info.Variant)
//	}
//
// # Lookup
//
// Lookup finds a specific entry by hook name and
// variant. Returns nil if no match is found.
//
//	info := messages.Lookup("qa-reminder", "qa-reminder")
//
// # Variants
//
// Variants returns all variant names for a given
// hook, enabling enumeration of available templates.
//
//	names := messages.Variants("gate")
//	// => ["nudge", "gate"]
//
// # Types
//
// HookMessageInfo describes a single hook message
// template with hook name, variant, category
// (customizable or ctx-specific), description, or
// optional template variable names.
package messages
