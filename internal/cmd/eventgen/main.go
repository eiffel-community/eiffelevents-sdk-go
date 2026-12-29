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

// Command eventgen generates Go types and constructors from Eiffel event
// schemas.
package main

import (
	"log"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatalf("Usage: %s SCHEMA_ROOT_DIR OUTPUT_DIR", filepath.Base(os.Args[0])) // nolint: gosec
	}
	schemas, err := findSchemas(os.Args[1])
	if err != nil {
		log.Fatalf("%s: %s", filepath.Base(os.Args[0]), err) // nolint: gosec
	}
	if err := generateTypes(schemas, "."); err != nil {
		log.Fatalf("%s: %s", filepath.Base(os.Args[0]), err) // nolint: gosec
	}
	if err := generateEventTypeTable(schemas, "eventtypetable.go"); err != nil {
		log.Fatalf("%s: %s", filepath.Base(os.Args[0]), err) // nolint: gosec
	}
}
