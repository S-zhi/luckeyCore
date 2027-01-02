package service

import (
	"lucky_project/config"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArtifactPathServiceBuildPath(t *testing.T) {
	svc := NewArtifactPathService()

	backendPath, err := svc.BuildPath(ArtifactCategoryWeights, StorageTargetBackend, "demo.pt")
	assert.NoError(t, err)
	want, err := filepath.Abs("weights/demo.pt")
	assert.NoError(t, err)
	assert.Equal(t, filepath.ToSlash(want), backendPath)

	baiduPath, err := svc.BuildPath(ArtifactCategoryDatasets, StorageTargetBaiduNetdisk, "demo.zip")
	assert.NoError(t, err)
	assert.Equal(t, "/project/luckyProject/datasets/demo.zip", baiduPath)

	otherPath, err := svc.BuildPath(ArtifactCategoryWeights, StorageTargetOtherLocal, "w.pt")
	assert.NoError(t, err)
	assert.Equal(t, "/project/luckyProject/weights/w.pt", otherPath)
}

func TestArtifactPathServiceGenerateStoredFileName(t *testing.T) {
	svc := NewArtifactPathService()

	name, err := svc.GenerateStoredFileName("yolov7_HRW_4.2k", "origin.pt")
	assert.NoError(t, err)
	assert.Equal(t, "yolov7_HRW_4.2k.pt", name)

	name2, err := svc.GenerateStoredFileName("", "yolo26n_v6.0.onnx")
	assert.NoError(t, err)
	assert.Equal(t, "yolo26n_v6.0.onnx", name2)
}

func TestConfiguredArtifactPaths(t *testing.T) {
	old := config.AppConfig
	t.Cleanup(func() { config.AppConfig = old })
	root := t.TempDir()
	config.AppConfig = &config.Config{Storage: config.StorageConfig{Root: root, BaiduRoot: "/cloud", OtherLocalRoot: "/remote"}}
	svc := NewArtifactPathService()
	assert.Equal(t, filepath.Join(root, "weights"), svc.BackendWeightsRoot)
	assert.Equal(t, filepath.Join(root, "datasets"), svc.BackendDatasetsRoot)
	assert.Equal(t, "/cloud/weights", svc.BaiduWeightsRoot)
	assert.Equal(t, "/remote/datasets", svc.OtherDatasetsRoot)
}
