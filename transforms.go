package main

import (
	runnel "github.com/runnelhq/sdk-go"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
)

const (
	tString  = runnel.TypeString
	tDecimal = runnel.TypeDecimal
	tDate    = runnel.TypeDate
)

// head are the fields of the invoice in every record of a line or a tax.
func head[T any]() []column[T] {
	return []column[T]{
		{"invoiceNumber", tString, "Invoice number (BT-1)", func(inv *invoice.Invoice, _ *T) any { return inv.Number }},
		{"invoiceDate", tDate, "Invoice date (BT-2)", func(inv *invoice.Invoice, _ *T) any { return inv.Date }},
		{"currency", tString, "Currency of the invoice (BT-5)", func(inv *invoice.Invoice, _ *T) any { return inv.Currency }},
	}
}

type lineColumn = column[invoice.Line]

var lineExplosion = explosion[invoice.Line]{
	items: func(inv *invoice.Invoice) []invoice.Line { return inv.Lines },
	columns: append(head[invoice.Line](),
		lineColumn{"lineId", tString, "Identifier of the line (BT-126)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.ID }},
		lineColumn{"parentLineId", tString, "Line this one is a sub-line of; null for others", func(_ *invoice.Invoice, l *invoice.Line) any { return l.ParentID }},
		lineColumn{"itemName", tString, "Name of the item (BT-153)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.ItemName }},
		lineColumn{"description", tString, "Description of the item (BT-154)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.Description }},
		lineColumn{"sellerItemId", tString, "Item number of the seller (BT-155)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.SellerItemID }},
		lineColumn{"buyerItemId", tString, "Item number of the buyer (BT-156)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.BuyerItemID }},
		lineColumn{"standardId", tString, "Standard identifier of the item, e.g. a GTIN (BT-157)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.StandardID.Value }},
		lineColumn{"quantity", tDecimal, "Invoiced quantity (BT-129)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.Quantity }},
		lineColumn{"unit", tString, "Unit of the quantity, e.g. H87 piece (BT-130)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.Unit }},
		lineColumn{"netPrice", tDecimal, "Net price of the item (BT-146)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.NetPrice }},
		lineColumn{"grossPrice", tDecimal, "Gross price of the item (BT-148)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.GrossPrice }},
		lineColumn{"priceDiscount", tDecimal, "Discount on the gross price (BT-147)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.PriceDiscount }},
		lineColumn{"baseQuantity", tDecimal, "Quantity the price refers to; null: 1 (BT-149)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.BaseQuantity }},
		lineColumn{"baseUnit", tString, "Unit of the base quantity (BT-150)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.BaseUnit }},
		lineColumn{"lineAmount", tDecimal, "Net amount of the line (BT-131)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.Amount }},
		lineColumn{"taxCategory", tString, "VAT category code (BT-151)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.TaxCategory }},
		lineColumn{"taxRate", tDecimal, "VAT rate in percent (BT-152)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.TaxRate }},
		lineColumn{"orderLineRef", tString, "Line of the purchase order (BT-132)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.OrderLineRef }},
		lineColumn{"accountingRef", tString, "Accounting reference of the buyer (BT-133)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.AccountingRef }},
		lineColumn{"periodStart", tDate, "Start of the invoicing period of the line (BT-134)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.Period.Start }},
		lineColumn{"periodEnd", tDate, "End of the invoicing period of the line (BT-135)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.Period.End }},
		lineColumn{"note", tString, "Note on the line (BT-127)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.Note }},
		lineColumn{"objectId", tString, "Identifier of the invoiced object (BT-128)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.ObjectID }},
		lineColumn{"originCountry", tString, "Country of origin of the item (BT-159)", func(_ *invoice.Invoice, l *invoice.Line) any { return l.OriginCountry }},
	),
}

type taxColumn = column[invoice.Tax]

var taxExplosion = explosion[invoice.Tax]{
	items: func(inv *invoice.Invoice) []invoice.Tax { return inv.Taxes },
	columns: append(head[invoice.Tax](),
		taxColumn{"category", tString, "VAT category code, e.g. S standard rate (BT-118)", func(_ *invoice.Invoice, t *invoice.Tax) any { return t.Category }},
		taxColumn{"rate", tDecimal, "VAT rate in percent (BT-119)", func(_ *invoice.Invoice, t *invoice.Tax) any { return t.Rate }},
		taxColumn{"base", tDecimal, "Taxable amount (BT-116)", func(_ *invoice.Invoice, t *invoice.Tax) any { return t.Base }},
		taxColumn{"amount", tDecimal, "VAT amount (BT-117)", func(_ *invoice.Invoice, t *invoice.Tax) any { return t.Amount }},
		taxColumn{"exemptionReason", tString, "Reason for the VAT exemption as text (BT-120)", func(_ *invoice.Invoice, t *invoice.Tax) any { return t.ExemptionReason }},
		taxColumn{"exemptionCode", tString, "Reason for the VAT exemption as code (BT-121)", func(_ *invoice.Invoice, t *invoice.Tax) any { return t.ExemptionCode }},
	),
}

const explodeErrors = "Records whose invoice cannot be read go to the error link with _error and _errorField: the field is " +
	"empty, the file is missing or too large, the document is a PDF, not well-formed XML or no supported e-invoice, or " +
	"an amount is not a decimal number or a date not YYYY-MM-DD. Without error link, the pipeline stops. Fails when " +
	"field is not in the records."

func addTransforms(p *runnel.Plugin) {
	runnel.AddTransform(p, runnel.Transform[explodeConfig]{
		Type:  "einvoice.lines",
		Label: "E-invoice lines",
		Description: "Reads the e-invoice each record names (a file or the XML) and passes on one record per invoice line, " +
			"the same for CII and UBL",
		Example: "type: einvoice.lines\nwith:\n  field: path\n",
		Reference: runnel.Reference{
			Outputs: lineExplosion.outputs(),
			Records: "Passes on one record per invoice line (sub-lines of XRechnung after their line), with the fields of the " +
				"incoming record unless keepInput is false; an invoice without lines yields no record.",
			Errors: explodeErrors,
			Limits: sourceLimits,
		},
		RecordErrors: true,
		Parallel:     true,
		Run:          lineExplosion.run,
		Init:         lineExplosion.init,
	})
	runnel.AddTransform(p, runnel.Transform[explodeConfig]{
		Type:  "einvoice.taxes",
		Label: "E-invoice VAT breakdown",
		Description: "Reads the e-invoice each record names (a file or the XML) and passes on one record per VAT category " +
			"and rate of its VAT breakdown",
		Example: "type: einvoice.taxes\nwith:\n  field: path\n",
		Reference: runnel.Reference{
			Outputs: taxExplosion.outputs(),
			Records: "Passes on one record per entry of the VAT breakdown, with the fields of the incoming record unless " +
				"keepInput is false.",
			Errors: explodeErrors,
			Limits: sourceLimits,
		},
		RecordErrors: true,
		Parallel:     true,
		Run:          taxExplosion.run,
		Init:         taxExplosion.init,
	})
}
