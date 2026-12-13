package xlsx

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

func gridWorkbook(t *testing.T, rows string) *Reader {
	t.Helper()
	var data bytes.Buffer
	zw := zip.NewWriter(&data)
	for name, contents := range map[string]string{
		"xl/workbook.xml":          `<workbook><sheets><sheet name="Grid"/></sheets></workbook>`,
		"xl/worksheets/sheet1.xml": `<worksheet><sheetData>` + rows + `</sheetData></worksheet>`,
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, contents); err != nil {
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
	t.Cleanup(func() { r.Close() })
	if !r.NextSheet() {
		t.Fatal("missing sheet")
	}
	return r
}

func TestWorksheetRejectsOutOfGridCoordinates(t *testing.T) {
	for _, row := range []string{"1048577", "9223372036854775807", "0", "-1", "invalid"} {
		t.Run("row/"+row, func(t *testing.T) {
			r := gridWorkbook(t, fmt.Sprintf(`<row r="%s"><c r="A1"><v>1</v></c></row>`, row))
			// One read must reject this row rather than starting to synthesize
			// potentially billions of blank rows from an impossible index.
			if r.Read() {
				t.Fatal("invalid row was reported as data")
			}
			if r.Err() == nil {
				t.Fatal("invalid row did not report an error")
			}
		})
	}
	for _, ref := range []string{"XFE1", "ZZZZZZZZZZZ1"} {
		t.Run("column/"+ref, func(t *testing.T) {
			r := gridWorkbook(t, fmt.Sprintf(`<row r="1"><c r="%s"><v>1</v></c></row>`, ref))
			if r.Read() {
				t.Fatal("out-of-grid cell was silently relocated to another column")
			}
			if r.Err() == nil {
				t.Fatal("invalid column did not report an error")
			}
		})
	}
}

func TestWorksheetBoundsImplicitColumns(t *testing.T) {
	r := gridWorkbook(t, `<row>`+strings.Repeat(`<c><v>1</v></c>`, 16385)+`</row>`)
	if r.Read() {
		t.Fatal("implicit cells exceeded XFD")
	}
	if r.Err() == nil {
		t.Fatal("too many implicit columns did not report an error")
	}
}

func TestWorksheetBoundsImplicitRows(t *testing.T) {
	r := gridWorkbook(t, `<row r="1048576"/><row/>`)
	// Inspect the streaming scanner to reach the limit without iterating a
	// million synthesized blank rows through the public cursor.
	if !r.scan.next() {
		t.Fatalf("last valid row was rejected: %v", r.scan.err)
	}
	if r.scan.next() {
		t.Fatal("implicit row exceeded the worksheet limit")
	}
	if r.scan.err == nil {
		t.Fatal("too many implicit rows did not report an error")
	}
}

func TestWorksheetAcceptsLastColumnAndMissingReferences(t *testing.T) {
	r := gridWorkbook(t, `<row><c><v>1</v></c><c r="XFD1"><v>2</v></c></row><row><c><v>3</v></c></row>`)
	if !r.Read() || len(r.Row()) != 16384 || r.Row()[16383].Value != int64(2) {
		t.Fatal("last valid column was rejected")
	}
	if !r.Read() || r.RowIndex() != 1 || len(r.Row()) != 1 || r.Row()[0].Value != int64(3) {
		t.Fatal("missing references no longer infer positions")
	}
	if r.Read() || r.Err() != nil {
		t.Fatalf("unexpected trailing row/error: %v", r.Err())
	}
}
