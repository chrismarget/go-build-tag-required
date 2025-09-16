package internal

import (
	"os"
	"path"
	"testing"

	"github.com/stretchr/testify/require"
)

func createFiles(t *testing.T, dir string, files []string) {
	t.Helper()

	for _, file := range files {
		if path.Dir(file) != "." {
			err := os.MkdirAll(path.Join(dir, path.Dir(file)), 0755)
			require.NoError(t, err)
		}

		_, err := os.Create(path.Join(dir, file))
		require.NoError(t, err)
	}
}

func createDir(t *testing.T, pattern string) string {
	t.Helper()

	dir, err := os.MkdirTemp(os.TempDir(), pattern)
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	return dir
}

func TestGoFilesInPath(t *testing.T) {
	type testCase struct {
		testfiles []string
		expected  []string
	}

	testCases := map[string]testCase{
		"empty": {},
		"no_go_files": {
			testfiles: []string{"foo", "bar"},
		},
		"single": {
			testfiles: []string{"foo.go"},
			expected:  []string{"foo.go"},
		},
		"single_with_others": {
			testfiles: []string{"foo.go", "bar", "baz"},
			expected:  []string{"foo.go"},
		},
		"multiple": {
			testfiles: []string{"foo.go", "bar.go"},
			expected:  []string{"foo.go", "bar.go"},
		},
		"multiple_with_others": {
			testfiles: []string{"foo.go", "bar.go", "baz", "bang"},
			expected:  []string{"foo.go", "bar.go"},
		},
	}

	for tName, tCase := range testCases {
		t.Run(tName, func(t *testing.T) {
			t.Parallel()

			dir := createDir(t, tName)
			createFiles(t, dir, tCase.testfiles)

			result, err := goFilesInPath(dir)
			require.NoError(t, err)

			expected := make([]string, len(tCase.expected))
			for i, e := range tCase.expected {
				expected[i] = path.Join(dir, e)
			}

			require.ElementsMatch(t, expected, result)
		})
	}
}

func TestGoFilesInPathRecursive(t *testing.T) {
	type testCase struct {
		testfiles []string
		expected  []string
	}

	testCases := map[string]testCase{
		"empty": {},
		"no_go_files": {
			testfiles: []string{"foo", "bar"},
		},
		"no_go_files_recursive": {
			testfiles: []string{"foo", "bar/baz", "baz/bang"},
		},
		"single": {
			testfiles: []string{"foo.go"},
			expected:  []string{"foo.go"},
		},
		"single_with_others": {
			testfiles: []string{"foo.go", "bar", "baz"},
			expected:  []string{"foo.go"},
		},
		"recursive_with_others": {
			testfiles: []string{"foo.go", "foo.gox", "foo/bar.go", "foo/bar.gox", "foo/baz.go", "foo/baz.gox"},
			expected:  []string{"foo.go", "foo/bar.go", "foo/baz.go"},
		},
	}

	for tName, tCase := range testCases {
		t.Run(tName, func(t *testing.T) {
			t.Parallel()

			dir := createDir(t, tName)
			createFiles(t, dir, tCase.testfiles)

			result, err := goFilesInPathRecursive(dir)
			require.NoError(t, err)

			expected := make([]string, len(tCase.expected))
			for i, e := range tCase.expected {
				expected[i] = path.Join(dir, e)
			}

			require.ElementsMatch(t, expected, result)
		})
	}
}
