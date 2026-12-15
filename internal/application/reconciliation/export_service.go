package reconciliation

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"html"
	"strings"

	rec "gastos-reconciler-go/internal/domain/reconciliation"
	"gastos-reconciler-go/internal/domain/shared"
)

type ExportService struct{ Repo rec.Repository }

// Rows builds a table for type=reconciliation|pending|differences.
func (s ExportService) Rows(ctx context.Context, tenantID, batchID, typ string) (string, [][]string, error) {
	switch typ {
	case "", "reconciliation":
		matches, err := s.Repo.ListMatches(ctx, tenantID, batchID)
		if err != nil {
			return "", nil, err
		}
		rows := [][]string{{"Lote", "Comprobante", "Emisor", "Folio", "UUID", "Fecha comprobante", "Total comprobante", "Movimiento banco", "Fecha banco", "Monto banco", "Tipo", "Puntaje", "Explicación"}}
		batches := map[string]string{}
		for _, m := range matches {
			doc, _ := s.Repo.GetDocument(ctx, tenantID, m.DocumentID)
			txn, _ := s.Repo.GetTransaction(ctx, tenantID, m.BankTransactionID)
			folio, ok := batches[m.BatchID]
			if !ok {
				if b, err := s.Repo.GetBatch(ctx, tenantID, m.BatchID); err == nil {
					folio = b.Folio
				}
				batches[m.BatchID] = folio
			}
			row := []string{folio, m.DocumentID, "", "", "", "", shared.Cents(m.DocumentTotalCents).String(), m.BankDescription, "", "", m.Kind, fmt.Sprint(m.Score), m.Explanation}
			if doc != nil {
				row[2], row[3], row[4] = doc.IssuerName, doc.Folio, doc.UUID
				if doc.IssuedAt != nil {
					row[5] = *doc.IssuedAt
				}
			}
			if txn != nil {
				row[8] = txn.TxnDate
				row[9] = shared.Cents(txn.AmountCents).String()
			}
			rows = append(rows, row)
		}
		return "conciliacion", rows, nil
	case "pending":
		docs, err := s.Repo.ListDocuments(ctx, tenantID, batchID, "", "")
		if err != nil {
			return "", nil, err
		}
		rows := [][]string{{"Tipo", "Fecha", "Descripción", "Emisor/Referencia", "Estado", "Monto"}}
		for _, d := range docs {
			if d.Status == "conciliado" || d.Status == "duplicado" {
				continue
			}
			fecha := ""
			if d.IssuedAt != nil {
				fecha = *d.IssuedAt
			}
			rows = append(rows, []string{"Comprobante", fecha, d.Description, d.IssuerName, d.Status, shared.Cents(d.TotalCents).String()})
		}
		txns, err := s.Repo.ListTransactions(ctx, tenantID, batchID, "sin_conciliar")
		if err != nil {
			return "", nil, err
		}
		for _, t := range txns {
			rows = append(rows, []string{"Movimiento banco", t.TxnDate, t.Description, t.Reference, t.Status, shared.Cents(t.AmountCents).String()})
		}
		return "pendientes", rows, nil
	case "differences":
		batches, err := s.Repo.ListBatches(ctx, tenantID)
		if err != nil {
			return "", nil, err
		}
		rows := [][]string{{"Lote", "Fuente", "Periodo", "Estado", "Esperado", "Comprobantes", "Banco", "Conciliado", "Diferencia"}}
		for _, b := range batches {
			if batchID != "" && b.ID != batchID {
				continue
			}
			rows = append(rows, []string{b.Folio, b.FundingSourceName, fmt.Sprintf("%04d-%02d", b.PeriodYear, b.PeriodMonth), b.Status,
				shared.Cents(b.ExpectedTotalCents).String(), shared.Cents(b.DocumentsTotalCents).String(),
				shared.Cents(b.BankTotalCents).String(), shared.Cents(b.MatchedTotalCents).String(),
				shared.Cents(b.DifferenceCents).String()})
		}
		return "diferencias", rows, nil
	default:
		return "", nil, shared.Validation("el tipo de exportación debe ser reconciliation, pending o differences")
	}
}

func RenderCSV(rows [][]string) []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM so Excel opens accents correctly
	w := csv.NewWriter(&buf)
	_ = w.WriteAll(rows)
	w.Flush()
	return buf.Bytes()
}

// RenderXLSX writes a real minimal .xlsx (zip of SpreadsheetML parts).
func RenderXLSX(sheet string, rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name, content string) error {
		f, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = f.Write([]byte(content))
		return err
	}
	colName := func(n int) string {
		s := ""
		for n >= 0 {
			s = string(rune('A'+n%26)) + s
			n = n/26 - 1
		}
		return s
	}
	var sheetXML strings.Builder
	sheetXML.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	sheetXML.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for r, row := range rows {
		fmt.Fprintf(&sheetXML, `<row r="%d">`, r+1)
		for c, val := range row {
			fmt.Fprintf(&sheetXML, `<c r="%s%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, colName(c), r+1, html.EscapeString(val))
		}
		sheetXML.WriteString(`</row>`)
	}
	sheetXML.WriteString(`</sheetData></worksheet>`)
	parts := []struct{ name, content string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="` + html.EscapeString(sheet) + `" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/worksheets/sheet1.xml", sheetXML.String()},
	}
	for _, p := range parts {
		if err := write(p.name, p.content); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

var _ = rec.Batch{}
