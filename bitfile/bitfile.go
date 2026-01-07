package bitfile

import (
	"fmt"
	"os"
)

type BitFile struct {
	File            *os.File
	Mask            uint8
	Rack            uint8
	PacifierCounter uint32
}

func NewInputBitFile(name string) (*BitFile, error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}

	return &BitFile{
		File:            file,
		Rack:            0,
		Mask:            0x80,
		PacifierCounter: 0,
	}, nil
}

func NewOutputBitFile(name string) (*BitFile, error) {
	file, err := os.Create(name)
	if err != nil {
		return nil, err
	}
	return &BitFile{
		File:            file,
		Rack:            0,
		Mask:            0x80,
		PacifierCounter: 0,
	}, nil
}

func (b *BitFile) Close() error {
	return b.File.Close()
}

func (b *BitFile) WriteBit(bit int) error {
	if bit == 1 {
		b.Rack |= (b.Mask)
	}
	b.Mask >>= 1
	if b.Mask == 0 {
		_, err := b.File.Write([]byte{byte(b.Rack)})
		if err != nil {
			return err
		}
		b.PacifierCounter++
		if b.PacifierCounter&4095 == 0 {
			fmt.Print(".")
		}
		b.Rack = 0
		b.Mask = 0x80
	}
	return nil
}

func (b *BitFile) WriteBits(code uint32, count int) error {
	mask := uint32(1 << (count - 1))
	for mask != 0 {
		if mask&code != 0 {
			b.Rack |= b.Mask
		}
		b.Mask >>= 1
		if b.Mask == 0 {
			_, err := b.File.Write([]byte{byte(b.Rack)})
			if err != nil {
				return err
			}
			b.PacifierCounter++
			if b.PacifierCounter&2047 == 0 {
				fmt.Print(".")
			}
			b.Rack = 0
			b.Mask = 0x80
		}
		mask >>= 1
	}
	return nil
}

func (b *BitFile) ReadBit() (int, error) {
	var value int
	if b.Mask == 0x80 {
		var r [1]byte
		_, err := b.File.Read(r[:])
		if err != nil {
			return -1, err
		}
		b.PacifierCounter++
		if b.PacifierCounter&2047 == 0 {
			fmt.Print(".")
		}
	}
	value = int(b.Rack & b.Mask)
	b.Mask >>= 1
	if b.Mask == 0x00 {
		b.Mask = 0x80
	}
	return value, nil
}

func (b *BitFile) ReadBits(count int) (uint32, error) {
	var value uint32
	mask := uint32(1 << (count - 1))
	for mask != 0 {
		if b.Mask == 0x80 {
			var r [1]byte
			_, err := b.File.Read(r[:])
			if err != nil {
				return 0, err
			}
			b.PacifierCounter++
			if b.PacifierCounter&2047 == 0 {
				fmt.Print(".")
			}
		}
		if b.Mask&b.Rack != 0 {
			value |= uint32(b.Mask)
		}
		b.Mask >>= 1
		if b.Mask == 0x00 {
			b.Mask = 0x80
		}
	}
	return value, nil
}
