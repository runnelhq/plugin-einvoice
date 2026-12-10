// Package cii reads an invoice in the syntax UN/CEFACT Cross Industry Invoice D16B (used by
// ZUGFeRD/Factur-X and XRechnung) into the model of EN 16931. The paths follow the syntax
// binding of EN 16931-3-3.
package cii

import (
	"strings"

	"github.com/runnelhq/plugin-einvoice/internal/invoice"
	"github.com/runnelhq/plugin-einvoice/internal/xmltree"
)

var p = xmltree.Paths{Namespaces: map[string]string{
	"rsm": "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100",
	"ram": "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100",
	"udt": "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100",
	"qdt": "urn:un:unece:uncefact:data:standard:QualifiedDataType:100",
}}

// Prefixes of the paths: the trade transaction and its agreement, delivery and settlement.
const (
	doc   = "rsm:ExchangedDocument/"
	trade = "rsm:SupplyChainTradeTransaction/"
	agr   = trade + "ram:ApplicableHeaderTradeAgreement/"
	dlv   = trade + "ram:ApplicableHeaderTradeDelivery/"
	stl   = trade + "ram:ApplicableHeaderTradeSettlement/"
)

// Read reads the invoice below the root element rsm:CrossIndustryInvoice.
func Read(root *xmltree.Node) *invoice.Invoice {
	v := func(path string) string { return p.Value(root, path) }
	inv := &invoice.Invoice{
		Number:                   v(doc + "ram:ID"),
		Date:                     invoice.Date(v(doc + "ram:IssueDateTime/udt:DateTimeString")),
		TypeCode:                 v(doc + "ram:TypeCode"),
		Currency:                 v(stl + "ram:InvoiceCurrencyCode"),
		TaxCurrency:              v(stl + "ram:TaxCurrencyCode"),
		TaxPointDate:             invoice.Date(v(stl + "ram:ApplicableTradeTax/ram:TaxPointDate/udt:DateString")),
		BuyerReference:           v(agr + "ram:BuyerReference"),
		ProjectReference:         v(agr + "ram:SpecifiedProcuringProject/ram:ID"),
		ContractReference:        v(agr + "ram:ContractReferencedDocument/ram:IssuerAssignedID"),
		OrderReference:           v(agr + "ram:BuyerOrderReferencedDocument/ram:IssuerAssignedID"),
		SalesOrderReference:      v(agr + "ram:SellerOrderReferencedDocument/ram:IssuerAssignedID"),
		ReceivingAdviceReference: v(dlv + "ram:ReceivingAdviceReferencedDocument/ram:IssuerAssignedID"),
		DespatchAdviceReference:  v(dlv + "ram:DespatchAdviceReferencedDocument/ram:IssuerAssignedID"),
		TenderReference:          v(agr + "ram:AdditionalReferencedDocument[ram:TypeCode=50]/ram:IssuerAssignedID"),
		InvoicedObject:           v(agr + "ram:AdditionalReferencedDocument[ram:TypeCode=130]/ram:IssuerAssignedID"),
		BuyerAccountingReference: v(stl + "ram:ReceivableSpecifiedTradeAccountingAccount/ram:ID"),
		Seller:                   party(p.First(root, agr+"ram:SellerTradeParty")),
		Buyer:                    party(p.First(root, agr+"ram:BuyerTradeParty")),
		Payee:                    party(p.First(root, stl+"ram:PayeeTradeParty")),
		TaxRepresentative:        party(p.First(root, agr+"ram:SellerTaxRepresentativeTradeParty")),
		Delivery: invoice.Delivery{
			Name:       v(dlv + "ram:ShipToTradeParty/ram:Name"),
			LocationID: firstID(p.First(root, dlv+"ram:ShipToTradeParty")),
			Date:       invoice.Date(v(dlv + "ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTimeString")),
			Address:    address(p.First(root, dlv+"ram:ShipToTradeParty/ram:PostalTradeAddress")),
		},
		Period: period(p.First(root, stl+"ram:BillingSpecifiedPeriod")),
	}
	for _, n := range p.All(root, doc+"ram:IncludedNote") {
		inv.Notes = append(inv.Notes, invoice.Note{Subject: p.Value(n, "ram:SubjectCode"), Text: p.Value(n, "ram:Content")})
	}
	for _, n := range p.All(root, stl+"ram:InvoiceReferencedDocument") {
		inv.PrecedingInvoices = append(inv.PrecedingInvoices, invoice.Reference{
			Number: p.Value(n, "ram:IssuerAssignedID"),
			Date:   invoice.Date(p.Value(n, "ram:FormattedIssueDateTime/qdt:DateTimeString")),
		})
	}
	readTerms(root, inv)
	inv.Payment = payment(root)
	inv.Payment.Discounts = invoice.Discounts(inv.PaymentTerms)
	inv.AllowanceCharges = allowances(p.All(root, stl+"ram:SpecifiedTradeAllowanceCharge"))
	inv.Totals = totals(root, inv.Currency, inv.TaxCurrency)
	inv.Taxes = taxes(p.All(root, stl+"ram:ApplicableTradeTax"))
	for _, n := range p.All(root, trade+"ram:IncludedSupplyChainTradeLineItem") {
		inv.Lines = append(inv.Lines, line(n))
	}
	return inv
}

// readTerms reads payment terms and due date; CII may have several terms.
func readTerms(root *xmltree.Node, inv *invoice.Invoice) {
	var terms []string
	for _, n := range p.All(root, stl+"ram:SpecifiedTradePaymentTerms") {
		if d := p.Value(n, "ram:Description"); d != "" {
			terms = append(terms, d)
		}
		if inv.DueDate == "" {
			inv.DueDate = invoice.Date(p.Value(n, "ram:DueDateDateTime/udt:DateTimeString"))
		}
	}
	inv.PaymentTerms = strings.Join(terms, "\n")
}

func party(n *xmltree.Node) invoice.Party {
	if n == nil {
		return invoice.Party{}
	}
	pt := invoice.Party{
		Name:              p.Value(n, "ram:Name"),
		TradingName:       p.Value(n, "ram:SpecifiedLegalOrganization/ram:TradingBusinessName"),
		LegalID:           id(p.First(n, "ram:SpecifiedLegalOrganization/ram:ID")),
		VATID:             p.Value(n, "ram:SpecifiedTaxRegistration/ram:ID[@schemeID=VA]"),
		TaxNumber:         p.Value(n, "ram:SpecifiedTaxRegistration/ram:ID[@schemeID=FC]"),
		LegalInfo:         p.Value(n, "ram:Description"),
		ElectronicAddress: id(p.First(n, "ram:URIUniversalCommunication/ram:URIID")),
		Address:           address(p.First(n, "ram:PostalTradeAddress")),
	}
	for _, m := range append(p.All(n, "ram:ID"), p.All(n, "ram:GlobalID")...) {
		pt.IDs = append(pt.IDs, id(m))
	}
	if c := p.First(n, "ram:DefinedTradeContact"); c != nil {
		pt.Contact = invoice.Contact{
			Name:  p.Value(c, "ram:PersonName"),
			Phone: p.Value(c, "ram:TelephoneUniversalCommunication/ram:CompleteNumber"),
			Email: p.Value(c, "ram:EmailURIUniversalCommunication/ram:URIID"),
		}
		if pt.Contact.Name == "" {
			pt.Contact.Name = p.Value(c, "ram:DepartmentName")
		}
	}
	return pt
}

func id(n *xmltree.Node) invoice.ID {
	if n == nil {
		return invoice.ID{}
	}
	return invoice.ID{Value: n.Text, Scheme: n.AttrValue("schemeID")}
}

// firstID is the first identifier of a party: ram:ID or ram:GlobalID.
func firstID(n *xmltree.Node) invoice.ID {
	if m := p.First(n, "ram:ID"); m != nil {
		return id(m)
	}
	return id(p.First(n, "ram:GlobalID"))
}

func address(n *xmltree.Node) invoice.Address {
	return invoice.Address{
		Line1:      p.Value(n, "ram:LineOne"),
		Line2:      p.Value(n, "ram:LineTwo"),
		Line3:      p.Value(n, "ram:LineThree"),
		City:       p.Value(n, "ram:CityName"),
		PostalCode: p.Value(n, "ram:PostcodeCode"),
		Region:     p.Value(n, "ram:CountrySubDivisionName"),
		Country:    p.Value(n, "ram:CountryID"),
	}
}

func period(n *xmltree.Node) invoice.Period {
	return invoice.Period{
		Start: invoice.Date(p.Value(n, "ram:StartDateTime/udt:DateTimeString")),
		End:   invoice.Date(p.Value(n, "ram:EndDateTime/udt:DateTimeString")),
	}
}

func payment(root *xmltree.Node) invoice.Payment {
	var pay invoice.Payment
	pay.Reference = p.Value(root, stl+"ram:PaymentReference")
	pay.DirectDebit = invoice.Debit{
		MandateID:  p.Value(root, stl+"ram:SpecifiedTradePaymentTerms/ram:DirectDebitMandateID"),
		CreditorID: p.Value(root, stl+"ram:CreditorReferenceID"),
	}
	for i, n := range p.All(root, stl+"ram:SpecifiedTradeSettlementPaymentMeans") {
		if i == 0 {
			pay.MeansCode = p.Value(n, "ram:TypeCode")
			pay.MeansText = p.Value(n, "ram:Information")
		}
		if acc := p.First(n, "ram:PayeePartyCreditorFinancialAccount"); acc != nil {
			iban := p.Value(acc, "ram:IBANID")
			if iban == "" {
				iban = p.Value(acc, "ram:ProprietaryID")
			}
			pay.Accounts = append(pay.Accounts, invoice.Account{
				IBAN: iban, Name: p.Value(acc, "ram:AccountName"),
				BIC: p.Value(n, "ram:PayeeSpecifiedCreditorFinancialInstitution/ram:BICID"),
			})
		}
		if c := p.First(n, "ram:ApplicableTradeSettlementFinancialCard"); c != nil && pay.Card.Number == "" {
			pay.Card = invoice.Card{Number: p.Value(c, "ram:ID"), Holder: p.Value(c, "ram:CardholderName")}
		}
		if a := p.Value(n, "ram:PayerPartyDebtorFinancialAccount/ram:IBANID"); a != "" && pay.DirectDebit.Account == "" {
			pay.DirectDebit.Account = a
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
			Charge:      p.Value(n, "ram:ChargeIndicator/udt:Indicator") == "true",
			Amount:      invoice.A(p.Value(n, "ram:ActualAmount")),
			Base:        invoice.A(p.Value(n, "ram:BasisAmount")),
			Percent:     invoice.A(p.Value(n, "ram:CalculationPercent")),
			TaxCategory: p.Value(n, "ram:CategoryTradeTax/ram:CategoryCode"),
			TaxRate:     invoice.A(p.Value(n, "ram:CategoryTradeTax/ram:RateApplicablePercent")),
			Reason:      p.Value(n, "ram:Reason"),
			ReasonCode:  p.Value(n, "ram:ReasonCode"),
		})
	}
	return out
}

func totals(root *xmltree.Node, currency, taxCurrency string) invoice.Totals {
	s := p.First(root, stl+"ram:SpecifiedTradeSettlementHeaderMonetarySummation")
	a := func(path string) invoice.Amount { return invoice.A(p.Value(s, path)) }
	t := invoice.Totals{
		LineTotal:      a("ram:LineTotalAmount"),
		AllowanceTotal: a("ram:AllowanceTotalAmount"),
		ChargeTotal:    a("ram:ChargeTotalAmount"),
		Net:            a("ram:TaxBasisTotalAmount"),
		Gross:          a("ram:GrandTotalAmount"),
		Prepaid:        a("ram:TotalPrepaidAmount"),
		Rounding:       a("ram:RoundingAmount"),
		Due:            a("ram:DuePayableAmount"),
	}
	// BT-110 has the currency of the invoice (or none), BT-111 the tax currency.
	for _, n := range p.All(s, "ram:TaxTotalAmount") {
		switch c := n.AttrValue("currencyID"); {
		case taxCurrency != "" && taxCurrency != currency && c == taxCurrency:
			t.TaxInTaxCurrency = invoice.A(n.Text)
		case t.Tax.Text == "":
			t.Tax = invoice.A(n.Text)
		}
	}
	return t
}

func taxes(nodes []*xmltree.Node) []invoice.Tax {
	var out []invoice.Tax
	for _, n := range nodes {
		out = append(out, invoice.Tax{
			Category:        p.Value(n, "ram:CategoryCode"),
			Rate:            invoice.A(p.Value(n, "ram:RateApplicablePercent")),
			Base:            invoice.A(p.Value(n, "ram:BasisAmount")),
			Amount:          invoice.A(p.Value(n, "ram:CalculatedAmount")),
			ExemptionReason: p.Value(n, "ram:ExemptionReason"),
			ExemptionCode:   p.Value(n, "ram:ExemptionReasonCode"),
		})
	}
	return out
}
