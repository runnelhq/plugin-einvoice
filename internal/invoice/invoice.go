// Package invoice is the semantic model of an e-invoice after EN 16931, the same for the
// syntaxes CII and UBL. The JSON names are the names of the output of einvoice.read; the tag
// bt names the business term of EN 16931 and doc describes the field for the reference.
// Texts, codes and dates are text; amounts, quantities and percentages are Amount, exact as
// written in the invoice.
package invoice

// Invoice is the header of an invoice with its parties, payment, taxes and totals.
type Invoice struct {
	Number                   string      `json:"number" bt:"BT-1" doc:"Invoice number"`
	Date                     string      `json:"date" bt:"BT-2" doc:"Invoice date as YYYY-MM-DD"`
	TypeCode                 string      `json:"typeCode" bt:"BT-3" doc:"Type of the invoice (UNTDID 1001), e.g. 380 invoice, 381 credit note"`
	Currency                 string      `json:"currency" bt:"BT-5" doc:"Currency of the invoice (ISO 4217), e.g. EUR"`
	TaxCurrency              string      `json:"taxCurrency" bt:"BT-6" doc:"Currency of the VAT amount in accounting currency; empty if the same"`
	TaxPointDate             string      `json:"taxPointDate" bt:"BT-7" doc:"Date the VAT becomes due as YYYY-MM-DD"`
	DueDate                  string      `json:"dueDate" bt:"BT-9" doc:"Due date of the payment as YYYY-MM-DD"`
	BuyerReference           string      `json:"buyerReference" bt:"BT-10" doc:"Reference of the buyer, in XRechnung the Leitweg-ID"`
	ProjectReference         string      `json:"projectReference" bt:"BT-11" doc:"Project reference"`
	ContractReference        string      `json:"contractReference" bt:"BT-12" doc:"Contract reference"`
	OrderReference           string      `json:"orderReference" bt:"BT-13" doc:"Purchase order reference of the buyer"`
	SalesOrderReference      string      `json:"salesOrderReference" bt:"BT-14" doc:"Sales order reference of the seller"`
	ReceivingAdviceReference string      `json:"receivingAdviceReference" bt:"BT-15" doc:"Receiving advice reference"`
	DespatchAdviceReference  string      `json:"despatchAdviceReference" bt:"BT-16" doc:"Despatch advice reference"`
	TenderReference          string      `json:"tenderReference" bt:"BT-17" doc:"Tender or lot reference"`
	InvoicedObject           string      `json:"invoicedObject" bt:"BT-18" doc:"Identifier of the invoiced object, e.g. a meter"`
	BuyerAccountingReference string      `json:"buyerAccountingReference" bt:"BT-19" doc:"Accounting reference of the buyer (cost centre)"`
	PaymentTerms             string      `json:"paymentTerms" bt:"BT-20" doc:"Payment terms as text, in XRechnung with cash discounts like #SKONTO#TAGE=14#PROZENT=2.00#"`
	Notes                    []Note      `json:"notes" bt:"BG-1" doc:"Notes on the invoice"`
	PrecedingInvoices        []Reference `json:"precedingInvoices" bt:"BG-3" doc:"Preceding invoices, e.g. the invoice a credit note corrects"`
	Seller                   Party       `json:"seller" bt:"BG-4" doc:"Seller"`
	Buyer                    Party       `json:"buyer" bt:"BG-7" doc:"Buyer"`
	Payee                    Party       `json:"payee" bt:"BG-10" doc:"Payee, if not the seller"`
	TaxRepresentative        Party       `json:"taxRepresentative" bt:"BG-11" doc:"Tax representative of the seller"`
	Delivery                 Delivery    `json:"delivery" bt:"BG-13" doc:"Delivery"`
	Period                   Period      `json:"period" bt:"BG-14" doc:"Invoicing period"`
	Payment                  Payment     `json:"payment" bt:"BG-16" doc:"Payment instructions"`
	AllowanceCharges         []Allowance `json:"allowanceCharges" bt:"BG-20" doc:"Allowances and charges on document level"`
	Totals                   Totals      `json:"totals" bt:"BG-22" doc:"Document totals"`
	Taxes                    []Tax       `json:"taxes" bt:"BG-23" doc:"VAT breakdown, one entry per category and rate"`
	Lines                    []Line      `json:"-"`
}

// Note is a note on the invoice (BG-1).
type Note struct {
	Subject string `json:"subject" bt:"BT-21" doc:"Subject code of the note (UNTDID 4451), e.g. AAI"`
	Text    string `json:"text" bt:"BT-22" doc:"Text of the note"`
}

// Reference is a preceding invoice (BG-3).
type Reference struct {
	Number string `json:"number" bt:"BT-25" doc:"Number of the preceding invoice"`
	Date   string `json:"date" bt:"BT-26" doc:"Date of the preceding invoice as YYYY-MM-DD"`
}

// Party is the seller (BG-4), the buyer (BG-7), the payee (BG-10) or the tax representative
// (BG-11). Not every field exists for every party in EN 16931; those stay empty. The business
// terms differ by party (e.g. name BT-27 of the seller, BT-44 of the buyer).
type Party struct {
	Name              string  `json:"name" doc:"Name"`
	TradingName       string  `json:"tradingName" doc:"Trading name"`
	IDs               []ID    `json:"ids" doc:"Identifiers, e.g. a GLN or the creditor ID"`
	LegalID           ID      `json:"legalId" doc:"Legal registration identifier, e.g. the number in the commercial register"`
	VATID             string  `json:"vatId" doc:"VAT identifier (USt-IdNr.), e.g. DE123456789"`
	TaxNumber         string  `json:"taxNumber" doc:"Tax registration number (Steuernummer)"`
	LegalInfo         string  `json:"legalInfo" doc:"Additional legal information, e.g. share capital"`
	ElectronicAddress ID      `json:"electronicAddress" doc:"Electronic address, e.g. an e-mail address with scheme EM"`
	Address           Address `json:"address" doc:"Postal address"`
	Contact           Contact `json:"contact" doc:"Contact"`
}

// ID is an identifier with its scheme.
type ID struct {
	Value  string `json:"value" doc:"The identifier"`
	Scheme string `json:"scheme" doc:"The scheme of the identifier (ISO 6523 ICD or EAS), e.g. 0088 for a GLN; empty if none"`
}

// Address is a postal address (BG-5, BG-8, BG-12, BG-15).
type Address struct {
	Line1      string `json:"line1" doc:"Address line 1, usually street and number"`
	Line2      string `json:"line2" doc:"Address line 2"`
	Line3      string `json:"line3" doc:"Address line 3"`
	City       string `json:"city" doc:"City"`
	PostalCode string `json:"postalCode" doc:"Postal code"`
	Region     string `json:"region" doc:"Country subdivision"`
	Country    string `json:"country" doc:"Country code (ISO 3166-1), e.g. DE"`
}

// Contact is a contact (BG-6, BG-9).
type Contact struct {
	Name  string `json:"name" doc:"Contact person or department"`
	Phone string `json:"phone" doc:"Telephone number"`
	Email string `json:"email" doc:"E-mail address"`
}

// Delivery is the delivery information (BG-13).
type Delivery struct {
	Name       string  `json:"name" bt:"BT-70" doc:"Name of the party the goods are delivered to"`
	LocationID ID      `json:"locationId" bt:"BT-71" doc:"Identifier of the delivery location"`
	Date       string  `json:"date" bt:"BT-72" doc:"Actual delivery date as YYYY-MM-DD"`
	Address    Address `json:"address" bt:"BG-15" doc:"Delivery address"`
}

// Period is a period of time (BG-14, BG-26).
type Period struct {
	Start string `json:"start" bt:"BT-73" doc:"Start date as YYYY-MM-DD"`
	End   string `json:"end" bt:"BT-74" doc:"End date as YYYY-MM-DD"`
}

// Payment are the payment instructions (BG-16).
type Payment struct {
	MeansCode   string     `json:"meansCode" bt:"BT-81" doc:"Payment means (UNTDID 4461), e.g. 58 SEPA credit transfer, 59 SEPA direct debit"`
	MeansText   string     `json:"meansText" bt:"BT-82" doc:"Payment means as text"`
	Reference   string     `json:"reference" bt:"BT-83" doc:"Remittance information (Verwendungszweck)"`
	IBAN        string     `json:"iban" bt:"BT-84" doc:"Account of the payee: the IBAN of the first account (or another account identifier)"`
	BIC         string     `json:"bic" bt:"BT-86" doc:"BIC of the first account"`
	Accounts    []Account  `json:"accounts" bt:"BG-17" doc:"All accounts for credit transfers"`
	Card        Card       `json:"card" bt:"BG-18" doc:"Payment card"`
	DirectDebit Debit      `json:"directDebit" bt:"BG-19" doc:"Direct debit"`
	Discounts   []Discount `json:"discounts" doc:"Cash discounts from the payment terms in the syntax of XRechnung (#SKONTO#…#)"`
}

// Account is an account for a credit transfer (BG-17).
type Account struct {
	IBAN string `json:"iban" bt:"BT-84" doc:"IBAN or other account identifier"`
	Name string `json:"name" bt:"BT-85" doc:"Name of the account"`
	BIC  string `json:"bic" bt:"BT-86" doc:"BIC of the bank"`
}

// Card is a payment card (BG-18).
type Card struct {
	Number string `json:"number" bt:"BT-87" doc:"Last digits of the card number"`
	Holder string `json:"holder" bt:"BT-88" doc:"Name of the card holder"`
}

// Debit is a direct debit (BG-19).
type Debit struct {
	MandateID  string `json:"mandateId" bt:"BT-89" doc:"Reference of the mandate"`
	CreditorID string `json:"creditorId" bt:"BT-90" doc:"Creditor identifier of the seller"`
	Account    string `json:"account" bt:"BT-91" doc:"IBAN of the debited account"`
}

// Discount is a cash discount (Skonto) after the payment terms of XRechnung.
type Discount struct {
	Days    string `json:"days" doc:"Days after the invoice date"`
	Percent Amount `json:"percent" doc:"Discount in percent"`
	Base    Amount `json:"base" doc:"Base amount of the discount; empty: the amount due"`
}

// Allowance is an allowance or a charge (BG-20, BG-21, BG-27, BG-28).
type Allowance struct {
	Charge      bool   `json:"charge" doc:"true for a charge, false for an allowance"`
	Amount      Amount `json:"amount" bt:"BT-92" doc:"Amount without VAT"`
	Base        Amount `json:"base" bt:"BT-93" doc:"Base amount"`
	Percent     Amount `json:"percent" bt:"BT-94" doc:"Percentage of the base amount"`
	TaxCategory string `json:"taxCategory" bt:"BT-95" doc:"VAT category code"`
	TaxRate     Amount `json:"taxRate" bt:"BT-96" doc:"VAT rate in percent"`
	Reason      string `json:"reason" bt:"BT-97" doc:"Reason"`
	ReasonCode  string `json:"reasonCode" bt:"BT-98" doc:"Reason code (UNTDID 5189 for allowances, 7161 for charges)"`
}

// Totals are the document totals (BG-22).
type Totals struct {
	LineTotal        Amount `json:"lineTotal" bt:"BT-106" doc:"Sum of the line amounts"`
	AllowanceTotal   Amount `json:"allowanceTotal" bt:"BT-107" doc:"Sum of the allowances on document level"`
	ChargeTotal      Amount `json:"chargeTotal" bt:"BT-108" doc:"Sum of the charges on document level"`
	Net              Amount `json:"net" bt:"BT-109" doc:"Total without VAT"`
	Tax              Amount `json:"tax" bt:"BT-110" doc:"Total VAT"`
	TaxInTaxCurrency Amount `json:"taxInTaxCurrency" bt:"BT-111" doc:"Total VAT in the tax currency (BT-6)"`
	Gross            Amount `json:"gross" bt:"BT-112" doc:"Total with VAT"`
	Prepaid          Amount `json:"prepaid" bt:"BT-113" doc:"Paid amount"`
	Rounding         Amount `json:"rounding" bt:"BT-114" doc:"Rounding amount"`
	Due              Amount `json:"due" bt:"BT-115" doc:"Amount due for payment"`
}

// Tax is one entry of the VAT breakdown (BG-23).
type Tax struct {
	Category        string `json:"category" bt:"BT-118" doc:"VAT category code (UNTDID 5305), e.g. S standard rate, Z zero rate, E exempt, AE reverse charge"`
	Rate            Amount `json:"rate" bt:"BT-119" doc:"VAT rate in percent"`
	Base            Amount `json:"base" bt:"BT-116" doc:"Taxable amount"`
	Amount          Amount `json:"amount" bt:"BT-117" doc:"VAT amount"`
	ExemptionReason string `json:"exemptionReason" bt:"BT-120" doc:"Reason for the VAT exemption as text"`
	ExemptionCode   string `json:"exemptionCode" bt:"BT-121" doc:"Reason for the VAT exemption as code (VATEX)"`
}
