package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"testing"
	"time"
	"unicode/utf16"
)

func TestUTF16PackageParts(t *testing.T) {
	parts := map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="数据 🌍" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="rId1" Target="worksheets/data.xml"/></Relationships>`,
		"xl/styles.xml":              `<styleSheet><cellXfs><xf numFmtId="0"/><xf numFmtId="14"/></cellXfs></styleSheet>`,
		"xl/sharedStrings.xml":       `<sst><si><t>你好 🌍</t></si></sst>`,
		"xl/worksheets/data.xml":     `<worksheet><sheetData><row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" s="1"><v>44927</v></c><c r="C1" t="inlineStr"><is><t>内联</t></is></c></row></sheetData></worksheet>`,
	}
	for _, order := range []struct {
		name  string
		value binary.ByteOrder
	}{
		{"little-endian", binary.LittleEndian},
		{"big-endian", binary.BigEndian},
	} {
		for _, encodedPart := range []string{"all", "all-without-declaration", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml", "xl/sharedStrings.xml", "xl/worksheets/data.xml", "utf8-control"} {
			t.Run(order.name+"/"+encodedPart, func(t *testing.T) {
				var data bytes.Buffer
				zw := zip.NewWriter(&data)
				for name, contents := range parts {
					encoded := []byte(contents)
					if encodedPart == "all" || encodedPart == "all-without-declaration" || encodedPart == name {
						if encodedPart != "all-without-declaration" {
							contents = `<?xml version="1.0" encoding="UTF-16"?>` + contents
						}
						units := append([]uint16{0xfeff}, utf16.Encode([]rune(contents))...)
						encoded = make([]byte, len(units)*2)
						for i, unit := range units {
							order.value.PutUint16(encoded[i*2:], unit)
						}
					}
					w, err := zw.Create(name)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := w.Write(encoded); err != nil {
						t.Fatal(err)
					}
				}
				if err := zw.Close(); err != nil {
					t.Fatal(err)
				}
				r, err := Open(bytes.NewReader(data.Bytes()), int64(data.Len()))
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				if r.SheetCount() != 1 || !r.NextSheet() || r.SheetName() != "数据 🌍" {
					t.Fatal("workbook metadata was not decoded")
				}
				if !r.Read() {
					t.Fatalf("missing row: %v", r.Err())
				}
				row := r.Row()
				if len(row) != 3 {
					t.Fatalf("got %d cells, want 3", len(row))
				}
				if row[0].Value != "你好 🌍" || row[2].Value != "内联" {
					t.Fatalf("text was not decoded: %v", row)
				}
				if got, ok := row[1].Value.(time.Time); !ok || !got.Equal(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)) {
					t.Fatalf("date/style was not decoded: %v", row[1].Value)
				}
				if r.Read() || r.Err() != nil {
					t.Fatalf("unexpected trailing row/error: %v", r.Err())
				}
			})
		}
	}
}
