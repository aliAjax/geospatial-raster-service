package raster

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidDataset = errors.New("invalid raster dataset")
	ErrDatasetMissing = errors.New("raster dataset not found")
	ErrUnsafeTIFF     = errors.New("unsafe or malformed TIFF")
	ErrResourceLimit  = errors.New("resource limit exceeded")
)

type DatasetID string
type JobID string

type Dataset struct {
	ID            DatasetID       `json:"id"`
	Name          string          `json:"name"`
	ObjectKey     string          `json:"objectKey"`
	ContentDigest string          `json:"contentDigest"`
	Width         uint64          `json:"width"`
	Height        uint64          `json:"height"`
	Bands         []Band          `json:"bands"`
	CRS           string          `json:"crs"`
	Transform     AffineTransform `json:"transform"`
	NoData        *float64        `json:"noData,omitempty"`
	TileWidth     uint64          `json:"tileWidth"`
	TileHeight    uint64          `json:"tileHeight"`
	CreatedAt     time.Time       `json:"createdAt"`
	Version       int64           `json:"version"`
}

type Band struct {
	Index    int      `json:"index"`
	DataType string   `json:"dataType"`
	NoData   *float64 `json:"noData,omitempty"`
}
type AffineTransform struct{ OriginX, PixelWidth, RotateX, OriginY, RotateY, PixelHeight float64 }
type Tile struct {
	Z, X, Y uint32
	Digest  string
	Size    uint64
}
type Window struct{ MinX, MinY, MaxX, MaxY uint64 }

func (d Dataset) Validate() error {
	if d.ID == "" || d.Name == "" || d.ObjectKey == "" || d.Width == 0 || d.Height == 0 {
		return ErrInvalidDataset
	}
	if d.Width > 1<<32 || d.Height > 1<<32 || d.Width*d.Height > 1<<40 {
		return fmt.Errorf("%w: dimensions too large", ErrResourceLimit)
	}
	if len(d.Bands) == 0 || len(d.Bands) > 1024 {
		return fmt.Errorf("%w: bands", ErrInvalidDataset)
	}
	if d.TileWidth == 0 || d.TileHeight == 0 || d.TileWidth > 16384 || d.TileHeight > 16384 {
		return fmt.Errorf("%w: tile size", ErrInvalidDataset)
	}
	return nil
}

type InspectResult struct {
	Dataset  Dataset  `json:"dataset"`
	Format   string   `json:"format"`
	BigTIFF  bool     `json:"bigTiff"`
	Warnings []string `json:"warnings,omitempty"`
}
type Artifact struct {
	ID        string `json:"id"`
	JobID     JobID  `json:"jobId"`
	ObjectKey string `json:"objectKey"`
	Digest    string `json:"digest"`
	Size      uint64 `json:"size"`
}
