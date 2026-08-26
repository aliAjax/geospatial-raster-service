package raster

import (
	"encoding/binary"
	"testing"
)

func TestParseTIFFMissingDimensionsError(t *testing.T) {
	data := make([]byte, 11)
	data[0], data[1] = 'I', 'I'
	binary.LittleEndian.PutUint16(data[2:4], 42)
	binary.LittleEndian.PutUint32(data[4:8], 8)
	_, err := ParseTIFF(data, 1<<20)
	if err == nil {
		t.Fatal("expected missing dimensions error")
	}
}

func TestParseIFDEmptyEntryListAccepted(t *testing.T) {
	data := make([]byte, 10)
	data[0], data[1] = 'I', 'I'
	binary.LittleEndian.PutUint16(data[2:4], 42)
	binary.LittleEndian.PutUint32(data[4:8], 8)
	info := TIFFInfo{FirstIFD: 8, LittleEndian: true}
	if err := parseIFD(data, binary.LittleEndian, &info); err != nil {
		t.Fatalf("expected empty IFD to parse, got %v", err)
	}
}

func TestValidateCOGMMHeaderValid(t *testing.T) {
	data := make([]byte, 16)
	data[0], data[1] = 'M', 'M'
	binary.BigEndian.PutUint16(data[2:4], 42)
	r := ValidateCOG(data)
	if !r.Valid {
		t.Fatal("expected valid big-endian TIFF header")
	}
}

func TestCheckOffsetAtEndIsValid(t *testing.T) {
	if err := CheckOffset(10, 0, 10); err != nil {
		t.Fatalf("expected valid offset at end, got %v", err)
	}
}
