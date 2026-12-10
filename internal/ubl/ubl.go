// Package ubl reads an invoice or credit note in the syntax OASIS UBL 2.1 (used by
// XRechnung and Peppol BIS Billing) into the model of EN 16931. The paths follow the syntax
// binding of EN 16931-3-2.
package ubl

import (
	"strings"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
	"github.com/runnelhq/plugin-einvoice/internal/xmltree"
)

var p = xmltree.Paths{Namespaces: map[string]string{
	"cac": "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
	"cbc": "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
}}

// Read reads the invoice below the root element Invoice or CreditNote.
func Read(root *xmltree.Node) *invoice.Invoice {
	v := func(path string) string { return p.Value(root, path) }
	inv := &invoice.Invoice{
		Number:                   v("cbc:ID"),
		Date:                     v("cbc:IssueDate"),
		TypeCode:                 first(v("cbc:InvoiceTypeCode"), v("cbc:CreditNoteTypeCode")),
		Currency:                 v("cbc:DocumentCurrencyCode"),
		TaxCurrency:              v("cbc:TaxCurrencyCode"),
		TaxPointDate:             v("cbc:TaxPointDate"),
		DueDate:                  first(v("cbc:DueDate"), v("cac:PaymentMeans/cbc:PaymentDueDate")),
		BuyerReference:           v("cbc:BuyerReference"),
		ProjectReference:         first(v("cac:ProjectReference/cbc:ID"), v("cac:AdditionalDocumentReference[cbc:DocumentTypeCode=50]/cbc:ID")),
		ContractReference:        v("cac:ContractDocumentReference/cbc:ID"),
		OrderReference:           v("cac:OrderReference/cbc:ID"),
		SalesOrderReference:      v("cac:OrderReference/cbc:SalesOrderID"),
		ReceivingAdviceReference: v("cac:ReceiptDocumentReference/cbc:ID"),
		DespatchAdviceReference:  v("cac:DespatchDocumentReference/cbc:ID"),
		TenderReference:          v("cac:OriginatorDocumentReference/cbc:ID"),
		InvoicedObject:           v("cac:AdditionalDocumentReference[cbc:DocumentTypeCode=130]/cbc:ID"),
		BuyerAccountingReference: v("cbc:AccountingCost"),
		PaymentTerms:             strings.Join(p.Values(root, "cac:PaymentTerms/cbc:Note"), "\n"),
		Seller:                   party(p.First(root, "cac:AccountingSupplierParty/cac:Party")),
		Buyer:                    party(p.First(root, "cac:AccountingCustomerParty/cac:Party")),
		Payee:                    party(p.First(root, "cac:PayeeParty")),
		TaxRepresentative:        party(p.First(root, "cac:TaxRepresentativeParty")),
		Delivery: invoice.Delivery{
			Name:       v("cac:Delivery/cac:DeliveryParty/cac:PartyName/cbc:Name"),
			LocationID: id(p.First(root, "cac:Delivery/cac:DeliveryLocation/cbc:ID")),
			Date:       v("cac:Delivery/cbc:ActualDeliveryDate"),
			Address:    address(p.First(root, "cac:Delivery/cac:DeliveryLocation/cac:Address")),
		},
		Period: period(p.First(root, "cac:InvoicePeriod")),
	}
	for _, n := range p.All(root, "cbc:Note") {
		inv.Notes = append(inv.Notes, note(n.Text))
	}
	for _, n := range p.All(root, "cac:BillingReference/cac:InvoiceDocumentReference") {
		inv.PrecedingInvoices = append(inv.PrecedingInvoices, invoice.Reference{Number: p.Value(n, "cbc:ID"), Date: p.Value(n, "cbc:IssueDate")})
	}
	inv.Payment = payment(root)
	inv.Payment.Discounts = invoice.Discounts(inv.PaymentTerms)
	inv.AllowanceCharges = allowances(p.All(root, "cac:AllowanceCharge"))
	inv.Totals = totals(root, inv.Currency, inv.TaxCurrency)
	inv.Taxes = taxes(root, inv.Currency)
	for _, n := range append(p.All(root, "cac:InvoiceLine"), p.All(root, "cac:CreditNoteLine")...) {
		inv.Lines = appendLine(inv.Lines, n, "")
	}
	return inv
}

func first(values ...string) string {
	for _, s := range values {
		if s != "" {
			return s
		}
	}
	return ""
}

// note splits a note of XRechnung in UBL, #AAI#text, into subject code and text.
func note(s string) invoice.Note {
	if rest, ok := strings.CutPrefix(s, "#"); ok {
		if code, text, ok := strings.Cut(rest, "#"); ok && len(code) == 3 && strings.ToUpper(code) == code {
			return invoice.Note{Subject: code, Text: text}
		}
	}
	return invoice.Note{Text: s}
}

// party reads a party. The name (BT-27, BT-44) is the registration name of the legal entity;
// payee and tax representative have only a party name.
func party(n *xmltree.Node) invoice.Party {
	if n == nil {
		return invoice.Party{}
	}
	pt := invoice.Party{
		Name:              p.Value(n, "cac:PartyLegalEntity/cbc:RegistrationName"),
		TradingName:       p.Value(n, "cac:PartyName/cbc:Name"),
		LegalID:           id(p.First(n, "cac:PartyLegalEntity/cbc:CompanyID")),
		VATID:             p.Value(n, "cac:PartyTaxScheme[cac:TaxScheme/cbc:ID=VAT]/cbc:CompanyID"),
		TaxNumber:         p.Value(n, "cac:PartyTaxScheme[cac:TaxScheme/cbc:ID!=VAT]/cbc:CompanyID"),
		LegalInfo:         p.Value(n, "cac:PartyLegalEntity/cbc:CompanyLegalForm"),
		ElectronicAddress: id(p.First(n, "cbc:EndpointID")),
		Address:           address(p.First(n, "cac:PostalAddress")),
	}
	if pt.Name == "" {
		pt.Name, pt.TradingName = pt.TradingName, ""
	}
	// The creditor identifier (BT-90) has the scheme SEPA; it belongs to the direct debit.
	for _, m := range p.All(n, "cac:PartyIdentification/cbc:ID[@schemeID!=SEPA]") {
		pt.IDs = append(pt.IDs, id(m))
	}
	if c := p.First(n, "cac:Contact"); c != nil {
		pt.Contact = invoice.Contact{Name: p.Value(c, "cbc:Name"), Phone: p.Value(c, "cbc:Telephone"), Email: p.Value(c, "cbc:ElectronicMail")}
	}
	return pt
}

func id(n *xmltree.Node) invoice.ID {
	if n == nil {
		return invoice.ID{}
	}
	return invoice.ID{Value: n.Text, Scheme: n.AttrValue("schemeID")}
}

func address(n *xmltree.Node) invoice.Address {
	return invoice.Address{
		Line1:      p.Value(n, "cbc:StreetName"),
		Line2:      p.Value(n, "cbc:AdditionalStreetName"),
		Line3:      p.Value(n, "cac:AddressLine/cbc:Line"),
		City:       p.Value(n, "cbc:CityName"),
		PostalCode: p.Value(n, "cbc:PostalZone"),
		Region:     p.Value(n, "cbc:CountrySubentity"),
		Country:    p.Value(n, "cac:Country/cbc:IdentificationCode"),
	}
}

func period(n *xmltree.Node) invoice.Period {
	return invoice.Period{Start: p.Value(n, "cbc:StartDate"), End: p.Value(n, "cbc:EndDate")}
}

func payment(root *xmltree.Node) invoice.Payment {
	var pay invoice.Payment
	// BT-90 is an identifier of the seller, or of the payee if there is one, with scheme SEPA.
	pay.DirectDebit.CreditorID = p.Value(root, "cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID=SEPA]")
	if pay.DirectDebit.CreditorID == "" {
		pay.DirectDebit.CreditorID = p.Value(root, "cac:PayeeParty/cac:PartyIdentification/cbc:ID[@schemeID=SEPA]")
	}
	for i, n := range p.All(root, "cac:PaymentMeans") {
		if i == 0 {
			pay.MeansCode = p.Value(n, "cbc:PaymentMeansCode")
			pay.MeansText = p.Value(n, "cbc:PaymentMeansCode/@name")
			pay.Reference = p.Value(n, "cbc:PaymentID")
		}
		for _, acc := range p.All(n, "cac:PayeeFinancialAccount") {
			pay.Accounts = append(pay.Accounts, invoice.Account{
				IBAN: p.Value(acc, "cbc:ID"), Name: p.Value(acc, "cbc:Name"),
				BIC: p.Value(acc, "cac:FinancialInstitutionBranch/cbc:ID"),
			})
		}
		if c := p.First(n, "cac:CardAccount"); c != nil && pay.Card.Number == "" {
			pay.Card = invoice.Card{Number: p.Value(c, "cbc:PrimaryAccountNumberID"), Holder: p.Value(c, "cbc:HolderName")}
		}
		if m := p.First(n, "cac:PaymentMandate"); m != nil && pay.DirectDebit.MandateID == "" {
			pay.DirectDebit.MandateID = p.Value(m, "cbc:ID")
			pay.DirectDebit.Account = p.Value(m, "cac:PayerFinancialAccount/cbc:ID")
		}
	}
	if len(pay.Accounts) > 0 {
		pay.IBAN, pay.BIC = pay.Accounts[0].IBAN, pay.Accounts[0].BIC
	}
	return pay
}

func allowances(nodes []*xmltree.Node) []invoice.Allowance {
	var out []invoice.Allowance
	for _, n := range nodes {
		out = append(out, invoice.Allowance{
			Charge:      p.Value(n, "cbc:ChargeIndicator") == "true",
			Amount:      invoice.A(p.Value(n, "cbc:Amount")),
			Base:        invoice.A(p.Value(n, "cbc:BaseAmount")),
			Percent:     invoice.A(p.Value(n, "cbc:MultiplierFactorNumeric")),
			TaxCategory: p.Value(n, "cac:TaxCategory/cbc:ID"),
			TaxRate:     invoice.A(p.Value(n, "cac:TaxCategory/cbc:Percent")),
			Reason:      p.Value(n, "cbc:AllowanceChargeReason"),
			ReasonCode:  p.Value(n, "cbc:AllowanceChargeReasonCode"),
		})
	}
	return out
}

func totals(root *xmltree.Node, currency, taxCurrency string) invoice.Totals {
	s := p.First(root, "cac:LegalMonetaryTotal")
	a := func(path string) invoice.Amount { return invoice.A(p.Value(s, path)) }
	t := invoice.Totals{
		LineTotal:      a("cbc:LineExtensionAmount"),
		AllowanceTotal: a("cbc:AllowanceTotalAmount"),
		ChargeTotal:    a("cbc:ChargeTotalAmount"),
		Net:            a("cbc:TaxExclusiveAmount"),
		Gross:          a("cbc:TaxInclusiveAmount"),
		Prepaid:        a("cbc:PrepaidAmount"),
		Rounding:       a("cbc:PayableRoundingAmount"),
		Due:            a("cbc:PayableAmount"),
	}
	// BT-110 has the currency of the invoice, BT-111 the tax currency (BT-6).
	for _, n := range p.All(root, "cac:TaxTotal/cbc:TaxAmount") {
		switch c := n.AttrValue("currencyID"); {
		case taxCurrency != "" && taxCurrency != currency && c == taxCurrency:
			t.TaxInTaxCurrency = invoice.A(n.Text)
		case t.Tax.Text == "":
			t.Tax = invoice.A(n.Text)
		}
	}
	return t
}

// taxes reads the VAT breakdown: the subtotals of the tax total in the invoice currency.
func taxes(root *xmltree.Node, currency string) []invoice.Tax {
	var out []invoice.Tax
	for _, total := range p.All(root, "cac:TaxTotal") {
		if c := p.Value(total, "cbc:TaxAmount/@currencyID"); c != "" && currency != "" && c != currency {
			continue
		}
		for _, n := range p.All(total, "cac:TaxSubtotal") {
			out = append(out, invoice.Tax{
				Category:        p.Value(n, "cac:TaxCategory/cbc:ID"),
				Rate:            invoice.A(p.Value(n, "cac:TaxCategory/cbc:Percent")),
				Base:            invoice.A(p.Value(n, "cbc:TaxableAmount")),
				Amount:          invoice.A(p.Value(n, "cbc:TaxAmount")),
				ExemptionReason: p.Value(n, "cac:TaxCategory/cbc:TaxExemptionReason"),
				ExemptionCode:   p.Value(n, "cac:TaxCategory/cbc:TaxExemptionReasonCode"),
			})
		}
	}
	return out
}
