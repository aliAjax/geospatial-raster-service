package raster

import (
	"encoding/binary"
	"fmt"
	"io"
)

type TIFFInfo struct {
	LittleEndian          bool
	BigTIFF               bool
	FirstIFD              uint64
	Entries               uint64
	Width, Height         uint64
	TileWidth, TileHeight uint64
	Compression           uint64
	Samples               uint64
	Bits                  uint64
	NoData                *float64
}

const (
	maxIFDEntries  = 4096
	maxImageDim    = 1 << 32 // 2^32 pixels per side
	maxImagePixels = 1 << 40 // 2^40 total pixels
)

func ParseTIFF(data []byte, maxBytes uint64) (TIFFInfo, error) {
	if uint64(len(data)) > maxBytes {
		return TIFFInfo{}, fmt.Errorf("%w: input exceeds limit", ErrResourceLimit)
	}
	if len(data) < 8 {
		return TIFFInfo{}, ErrUnsafeTIFF
	}
	var order binary.ByteOrder = binary.BigEndian
	little := false
	if data[0] == 'I' && data[1] == 'I' {
		order = binary.LittleEndian
		little = true
	} else if data[0] != 'M' || data[1] != 'M' {
		return TIFFInfo{}, ErrUnsafeTIFF
	}
	magic := order.Uint16(data[2:4])
	info := TIFFInfo{LittleEndian: little}
	switch magic {
	case 42:
		info.FirstIFD = uint64(order.Uint32(data[4:8]))
	case 43:
		if len(data) < 16 || order.Uint16(data[4:6]) != 8 || order.Uint16(data[6:8]) != 0 {
			return TIFFInfo{}, fmt.Errorf("%w: invalid BigTIFF header", ErrUnsafeTIFF)
		}
		info.BigTIFF = true
		info.FirstIFD = order.Uint64(data[8:16])
	default:
		return TIFFInfo{}, fmt.Errorf("%w: magic %d", ErrUnsafeTIFF, magic)
	}
	if info.FirstIFD >= uint64(len(data)) {
		return TIFFInfo{}, fmt.Errorf("%w: IFD offset", ErrUnsafeTIFF)
	}
	if err := parseIFD(data, order, &info); err != nil {
		return TIFFInfo{}, err
	}
	if info.Width == 0 || info.Height == 0 {
		return TIFFInfo{}, fmt.Errorf("%w: missing width or height", ErrUnsafeTIFF)
	}
	if info.Width > maxImageDim || info.Height > maxImageDim || info.Width*info.Height > maxImagePixels {
		return TIFFInfo{}, fmt.Errorf("%w: dimensions too large", ErrResourceLimit)
	}
	if info.TileWidth == 0 {
		info.TileWidth = 256
	}
	if info.TileHeight == 0 {
		info.TileHeight = 256
	}
	if info.Samples == 0 {
		info.Samples = 1
	}
	if info.Bits == 0 {
		info.Bits = 8
	}
	return info, nil
}

func parseIFD(data []byte, order binary.ByteOrder, info *TIFFInfo) error {
	off := info.FirstIFD
	if info.BigTIFF {
		if off+8 > uint64(len(data)) {
			return ErrUnsafeTIFF
		}
		info.Entries = order.Uint64(data[off : off+8])
		if info.Entries > maxIFDEntries {
			return fmt.Errorf("%w: too many entries", ErrResourceLimit)
		}
		off += 8
		for i := uint64(0); i < info.Entries; i++ {
			if off+20 > uint64(len(data)) {
				return io.ErrUnexpectedEOF
			}
			tag := order.Uint16(data[off:])
			typ := order.Uint16(data[off+2:])
			count := order.Uint64(data[off+4:])
			val := data[off+12 : off+20]
			applyTag(tag, typ, count, val, data, order, info)
			off += 20
		}
	} else {
		if off+2 > uint64(len(data)) {
			return ErrUnsafeTIFF
		}
		info.Entries = uint64(order.Uint16(data[off:]))
		if info.Entries > maxIFDEntries {
			return fmt.Errorf("%w: too many entries", ErrResourceLimit)
		}
		off += 2
		for i := uint64(0); i < info.Entries; i++ {
			if off+12 > uint64(len(data)) {
				return io.ErrUnexpectedEOF
			}
			tag := order.Uint16(data[off:])
			typ := order.Uint16(data[off+2:])
			count := uint64(order.Uint32(data[off+4:]))
			val := data[off+8 : off+12]
			applyTag(tag, typ, count, val, data, order, info)
			off += 12
		}
	}
	return nil
}

func applyTag(tag, typ uint16, count uint64, inline, data []byte, order binary.ByteOrder, info *TIFFInfo) {
	read := func() (uint64, bool) {
		if count != 1 {
			return 0, false
		}
		if typ == 3 && len(inline) >= 2 {
			return uint64(order.Uint16(inline)), true
		}
		if typ == 4 && len(inline) >= 4 {
			return uint64(order.Uint32(inline)), true
		}
		if typ == 16 && len(inline) >= 8 {
			return order.Uint64(inline), true
		}
		return 0, false
	}
	if v, ok := read(); ok {
		switch tag {
		case 256:
			info.Width = v
		case 257:
			info.Height = v
		case 322:
			info.TileWidth = v
		case 323:
			info.TileHeight = v
		case 259:
			info.Compression = v
		case 277:
			info.Samples = v
		case 258:
			info.Bits = v
		}
	}
}
