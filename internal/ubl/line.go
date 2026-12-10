package ubl

import (
	"github.com/runnelhq/plugin-einvoice/internal/invoice"
	"github.com/runnelhq/plugin-einvoice/internal/xmltree"
)

// appendLine appends a line and its sub-lines (cac:SubInvoiceLine of XRechnung) after it.
func appendLine(lines []invoice.Line, n *xmltree.Node, parent string) []invoice.Line {
	l := line(n)
	l.ParentID = parent
	lines = append(lines, l)
	for _, sub := range append(p.All(n, "cac:SubInvoiceLine"), p.All(n, "cac:SubCreditNoteLine")...) {
		lines = appendLine(lines, sub, l.ID)
	}
	return lines
}

func line(n *xmltree.Node) invoice.Line {
	v := func(path string) string { return p.Value(n, path) }
	a := func(path string) invoice.Amount { return invoice.A(v(path)) }
	quantity := p.First(n, "cbc:InvoicedQuantity")
	if quantity == nil {
		quantity = p.First(n, "cbc:CreditedQuantity")
	}
	l := invoice.Line{
		ID:               v("cbc:ID"),
		Note:             v("cbc:Note"),
		ObjectID:         v("cac:DocumentReference[cbc:DocumentTypeCode=130]/cbc:ID"),
		Amount:           a("cbc:LineExtensionAmount"),
		OrderLineRef:     v("cac:OrderLineReference/cbc:LineID"),
		AccountingRef:    v("cbc:AccountingCost"),
		Period:           period(p.First(n, "cac:InvoicePeriod")),
		AllowanceCharges: allowances(p.All(n, "cac:AllowanceCharge")),
		NetPrice:         a("cac:Price/cbc:PriceAmount"),
		PriceDiscount:    a("cac:Price/cac:AllowanceCharge/cbc:Amount"),
		GrossPrice:       a("cac:Price/cac:AllowanceCharge/cbc:BaseAmount"),
		BaseQuantity:     a("cac:Price/cbc:BaseQuantity"),
		BaseUnit:         v("cac:Price/cbc:BaseQuantity/@unitCode"),
		TaxCategory:      v("cac:Item/cac:ClassifiedTaxCategory/cbc:ID"),
		TaxRate:          a("cac:Item/cac:ClassifiedTaxCategory/cbc:Percent"),
		ItemName:         v("cac:Item/cbc:Name"),
		Description:      v("cac:Item/cbc:Description"),
		SellerItemID:     v("cac:Item/cac:SellersItemIdentification/cbc:ID"),
		BuyerItemID:      v("cac:Item/cac:BuyersItemIdentification/cbc:ID"),
		StandardID:       id(p.First(n, "cac:Item/cac:StandardItemIdentification/cbc:ID")),
		OriginCountry:    v("cac:Item/cac:OriginCountry/cbc:IdentificationCode"),
	}
	if quantity != nil {
		l.Quantity, l.Unit = invoice.A(quantity.Text), quantity.AttrValue("unitCode")
	}
	for _, c := range p.All(n, "cac:Item/cac:CommodityClassification/cbc:ItemClassificationCode") {
		l.Classifications = append(l.Classifications, invoice.ID{Value: c.Text, Scheme: c.AttrValue("listID")})
	}
	for _, c := range p.All(n, "cac:Item/cac:AdditionalItemProperty") {
		l.Attributes = append(l.Attributes, invoice.Attribute{Name: p.Value(c, "cbc:Name"), Value: p.Value(c, "cbc:Value")})
	}
	return l
}
