package cii

import (
	"github.com/runnelhq/plugin-einvoice/internal/invoice"
	"github.com/runnelhq/plugin-einvoice/internal/xmltree"
)

// Prefixes of the paths in a line.
const (
	lineDoc = "ram:AssociatedDocumentLineDocument/"
	product = "ram:SpecifiedTradeProduct/"
	lineAgr = "ram:SpecifiedLineTradeAgreement/"
	lineStl = "ram:SpecifiedLineTradeSettlement/"
)

func line(n *xmltree.Node) invoice.Line {
	v := func(path string) string { return p.Value(n, path) }
	a := func(path string) invoice.Amount { return invoice.A(v(path)) }
	l := invoice.Line{
		ID:               v(lineDoc + "ram:LineID"),
		ParentID:         v(lineDoc + "ram:ParentLineID"),
		Note:             v(lineDoc + "ram:IncludedNote/ram:Content"),
		ObjectID:         v(lineStl + "ram:AdditionalReferencedDocument[ram:TypeCode=130]/ram:IssuerAssignedID"),
		Quantity:         a("ram:SpecifiedLineTradeDelivery/ram:BilledQuantity"),
		Unit:             v("ram:SpecifiedLineTradeDelivery/ram:BilledQuantity/@unitCode"),
		Amount:           a(lineStl + "ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount"),
		OrderLineRef:     v(lineAgr + "ram:BuyerOrderReferencedDocument/ram:LineID"),
		AccountingRef:    v(lineStl + "ram:ReceivableSpecifiedTradeAccountingAccount/ram:ID"),
		Period:           period(p.First(n, lineStl+"ram:BillingSpecifiedPeriod")),
		AllowanceCharges: allowances(p.All(n, lineStl+"ram:SpecifiedTradeAllowanceCharge")),
		NetPrice:         a(lineAgr + "ram:NetPriceProductTradePrice/ram:ChargeAmount"),
		PriceDiscount:    a(lineAgr + "ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ActualAmount"),
		GrossPrice:       a(lineAgr + "ram:GrossPriceProductTradePrice/ram:ChargeAmount"),
		TaxCategory:      v(lineStl + "ram:ApplicableTradeTax/ram:CategoryCode"),
		TaxRate:          a(lineStl + "ram:ApplicableTradeTax/ram:RateApplicablePercent"),
		ItemName:         v(product + "ram:Name"),
		Description:      v(product + "ram:Description"),
		SellerItemID:     v(product + "ram:SellerAssignedID"),
		BuyerItemID:      v(product + "ram:BuyerAssignedID"),
		StandardID:       id(p.First(n, product+"ram:GlobalID")),
		OriginCountry:    v(product + "ram:OriginTradeCountry/ram:ID"),
	}
	// The base quantity (BT-149, BT-150) is given with the net or with the gross price.
	base := p.First(n, lineAgr+"ram:NetPriceProductTradePrice/ram:BasisQuantity")
	if base == nil {
		base = p.First(n, lineAgr+"ram:GrossPriceProductTradePrice/ram:BasisQuantity")
	}
	if base != nil {
		l.BaseQuantity, l.BaseUnit = invoice.A(base.Text), base.AttrValue("unitCode")
	}
	for _, c := range p.All(n, product+"ram:DesignatedProductClassification/ram:ClassCode") {
		l.Classifications = append(l.Classifications, invoice.ID{Value: c.Text, Scheme: c.AttrValue("listID")})
	}
	for _, c := range p.All(n, product+"ram:ApplicableProductCharacteristic") {
		l.Attributes = append(l.Attributes, invoice.Attribute{Name: p.Value(c, "ram:Description"), Value: p.Value(c, "ram:Value")})
	}
	return l
}
