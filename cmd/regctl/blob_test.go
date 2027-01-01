// Copyright the regclient contributors.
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

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBlob(t *testing.T) {
	repo := "ocidir://../../testdata/testrepo"
	digBaseA, err := cobraTest(t, nil, "manifest", "get", repo+":b1", "--platform", "linux/amd64", "--format", "{{(index .Layers 0).Digest}}")
	if err != nil {
		t.Fatalf("failed getting layer digest: %v", err)
	}
	digBaseB, err := cobraTest(t, nil, "manifest", "get", repo+":b3", "--platform", "linux/amd64", "--format", "{{(index .Layers 0).Digest}}")
	if err != nil {
		t.Fatalf("failed getting layer digest: %v", err)
	}
	digConf1, err := cobraTest(t, nil, "manifest", "get", repo+":b1", "--platform", "linux/amd64", "--format", "{{.Config.Digest}}")
	if err != nil {
		t.Fatalf("failed getting layer digest: %v", err)
	}
	digConf3, err := cobraTest(t, nil, "manifest", "get", repo+":b3", "--platform", "linux/amd64", "--format", "{{.Config.Digest}}")
	if err != nil {
		t.Fatalf("failed getting layer digest: %v", err)
	}

	t.Run("Get", func(t *testing.T) {
		// run a get request
		out, err := cobraTest(t, nil, "blob", "get", repo, digBaseA)
		if err != nil {
			t.Fatalf("failed to blob get: %v", err)
		}
		if out == "" {
			t.Errorf("no blob output received")
		}
		// run a head request
		out, err = cobraTest(t, nil, "blob", "head", "--format", "{{printPretty .}}", repo, digBaseA)
		if err != nil {
			t.Errorf("failed to blob head: %v", err)
		}
		if out == "" {
			t.Errorf("no blob output received")
		}
		// get a file from the blob
		out, err = cobraTest(t, nil, "blob", "get-file", repo, digBaseA, "base.txt")
		if err != nil {
			t.Errorf("failed to blob get-file: %v", err)
		}
		if out != "A" {
			t.Errorf("unexpected blob get-file output, expected A, received %s", out)
		}
		// read a file from a blob into a local file
		dir := t.TempDir()
		outFile := filepath.Join(dir, "output.txt")
		out, err = cobraTest(t, nil, "blob", "get-file", repo, digBaseA, "base.txt", outFile)
		if err != nil {
			t.Errorf("failed to blob get-file: %v", err)
		}
		if out != "" {
			t.Errorf("unexpected blob get-file output, expected nothing, received %s", out)
		}
		outBody, err := os.ReadFile(outFile)
		if err != nil {
			t.Errorf("failed to read generated file: %v", err)
		}
		if !bytes.Equal(outBody, []byte("A\n")) {
			t.Errorf("unexpected blob get-file output to a file, expected A, received %s", outBody)
		}
	})

	t.Run("Put and Delete", func(t *testing.T) {
		dir := t.TempDir()
		bufStr := "hello world"
		cobraOpts := cobraTestOpts{
			stdin: bytes.NewBufferString(bufStr),
		}
		// put a blob
		dig, err := cobraTest(t, &cobraOpts, "blob", "put", "--format", "{{println .Digest}}", "ocidir://"+filepath.ToSlash(dir))
		if err != nil {
			t.Fatalf("failed to put blob: %v", err)
		}
		// get the blob from the tempdir
		out, err := cobraTest(t, nil, "blob", "get", "--format", "{{printPretty .}}", "ocidir://"+filepath.ToSlash(dir), dig)
		if err != nil {
			t.Errorf("failed to blob get: %v", err)
		}
		if out != bufStr {
			t.Errorf("unexpected blob output, expected %s, received %s", bufStr, out)
		}
		// delete the blob
		_, err = cobraTest(t, nil, "blob", "delete", "ocidir://"+filepath.ToSlash(dir), dig)
		if err != nil {
			t.Fatalf("failed to delete blob: %v", err)
		}
		// verify blob was deleted
		_, err = cobraTest(t, nil, "blob", "get", "--format", "{{printPretty .}}", "ocidir://"+filepath.ToSlash(dir), dig)
		if err == nil {
			t.Errorf("get deleted blob did not fail")
		}
	})

	t.Run("Copy", func(t *testing.T) {
		dir := t.TempDir()
		// copy the blob to the tempdir
		_, err := cobraTest(t, nil, "blob", "copy", repo, "ocidir://"+filepath.ToSlash(dir), digBaseA)
		if err != nil {
			t.Fatalf("failed to blob copy: %v", err)
		}
		// get the blob from the tempdir
		out, err := cobraTest(t, nil, "blob", "get", "--format", "{{printPretty .}}", "ocidir://"+filepath.ToSlash(dir), digBaseA)
		if err != nil {
			t.Errorf("failed to blob get: %v", err)
		}
		if out == "" {
			t.Errorf("no blob output received")
		}
	})

	t.Run("Diff", func(t *testing.T) {
		// diff the layers between two images
		out, err := cobraTest(t, nil, "blob", "diff-layer", repo, digBaseA, repo, digBaseB)
		if err != nil {
			t.Fatalf("failed to diff layers: %v", err)
		}
		if out == "" {
			t.Errorf("no output received from diff-layer")
		}
		// diff the config between two images
		out, err = cobraTest(t, nil, "blob", "diff-config", repo, digConf1, repo, digConf3)
		if err != nil {
			t.Fatalf("failed to diff config: %v", err)
		}
		if out == "" {
			t.Errorf("no output received from diff-config")
		}
	})
}
