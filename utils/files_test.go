package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadLines(t *testing.T) {
	expected := []string{"1", "2", "a", "b", "c d f", "1 4 5"}
	res, err := readLines("testdata/somelines")
	assert.NoError(t, err)
	assert.Equal(t, expected, res)
}

func TestAppendFiles(t *testing.T) {
	expected := []string{"0", "1", "2", "3", "4", "5", "6"}
	content, err := os.ReadFile("testdata/odoo_cfg")
	assert.NoError(t, err)
	odooCfg := filepath.Join(t.TempDir(), "odoo_cfg")
	assert.NoError(t, os.WriteFile(odooCfg, content, 0o600))

	err = appendFiles(odooCfg, "testdata/odoo.d")
	assert.NoError(t, err)
	res, err := readLines(odooCfg)
	assert.NoError(t, err)
	assert.Equal(t, expected, res)
}
