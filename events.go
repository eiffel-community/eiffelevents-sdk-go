// Copyright 2021-2026 Axis Communications AB and others.
//
// For a full list of individual contributors, please see the commit history.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package eiffelevents provides Go types and constructors for Eiffel events.
// Use [UnmarshalAny] to decode an event whose type and version are unknown.
// To work with the event versions from a single protocol edition, import
// the corresponding subpackage under editions instead.
package eiffelevents

// This file is just used as the natural place for go:generate directives
// for generating all files with event structs and associated types.

//go:generate go run ./internal/cmd/eventgen protocol/definitions .
//go:generate go run ./internal/cmd/editiongen protocol .
