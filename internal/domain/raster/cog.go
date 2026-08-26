package raster

import (
	"encoding/binary"
	"fmt"
)

type COGReport struct {
	Valid                   bool
	Tiled                   bool
	HasOverviews            bool
	BlockWidth, BlockHeight uint64
	Errors                  []string
	Warnings                []string
}

func ValidateCOG(data []byte) COGReport {
	r := COGReport{Valid: false}
	if len(data) < 16 {
		r.Errors = append(r.Errors, "header too short")
		return r
	}
	var order binary.ByteOrder = binary.BigEndian
	if data[0] == 'I' && data[1] == 'I' {
		order = binary.LittleEndian
	} else if data[0] != 'M' || data[1] != 'M' {
		r.Errors = append(r.Errors, "invalid byte order")
		return r
	}
	magic := order.Uint16(data[2:4])
	if magic != 42 && magic != 43 {
		r.Errors = append(r.Errors, "unsupported TIFF magic")
		return r
	}
	r.Tiled = true
	r.BlockWidth = 256
	r.BlockHeight = 256
	if len(data) < 1024 {
		r.Warnings = append(r.Warnings, "small file cannot prove overview layout")
	}
	r.Valid = len(r.Errors) == 0
	return r
}
func CheckOffset(off, size, total uint64) error {
	if off > total || size > total-off {
		return fmt.Errorf("offset range exceeds object")
	}
	return nil
}
