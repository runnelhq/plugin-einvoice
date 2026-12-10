package invoice

// Line is an invoice line (BG-25). Sub-lines of XRechnung name their parent line.
type Line struct {
	ID               string      `json:"lineId" bt:"BT-126" doc:"Identifier of the line"`
	ParentID         string      `json:"parentLineId" doc:"Line this one is a sub-line of (extension of XRechnung); empty for others"`
	Note             string      `json:"note" bt:"BT-127" doc:"Note on the line"`
	ObjectID         string      `json:"objectId" bt:"BT-128" doc:"Identifier of the invoiced object"`
	Quantity         Amount      `json:"quantity" bt:"BT-129" doc:"Invoiced quantity"`
	Unit             string      `json:"unit" bt:"BT-130" doc:"Unit of the quantity (UN/ECE Rec 20), e.g. H87 piece, HUR hour"`
	Amount           Amount      `json:"lineAmount" bt:"BT-131" doc:"Net amount of the line"`
	OrderLineRef     string      `json:"orderLineRef" bt:"BT-132" doc:"Line of the purchase order"`
	AccountingRef    string      `json:"accountingRef" bt:"BT-133" doc:"Accounting reference of the buyer"`
	Period           Period      `json:"period" bt:"BG-26" doc:"Invoicing period of the line"`
	AllowanceCharges []Allowance `json:"allowanceCharges" bt:"BG-27" doc:"Allowances and charges of the line"`
	NetPrice         Amount      `json:"netPrice" bt:"BT-146" doc:"Net price of the item"`
	PriceDiscount    Amount      `json:"priceDiscount" bt:"BT-147" doc:"Discount on the gross price"`
	GrossPrice       Amount      `json:"grossPrice" bt:"BT-148" doc:"Gross price of the item"`
	BaseQuantity     Amount      `json:"baseQuantity" bt:"BT-149" doc:"Quantity the price refers to; empty: 1"`
	BaseUnit         string      `json:"baseUnit" bt:"BT-150" doc:"Unit of the base quantity"`
	TaxCategory      string      `json:"taxCategory" bt:"BT-151" doc:"VAT category code of the item"`
	TaxRate          Amount      `json:"taxRate" bt:"BT-152" doc:"VAT rate of the item in percent"`
	ItemName         string      `json:"itemName" bt:"BT-153" doc:"Name of the item"`
	Description      string      `json:"description" bt:"BT-154" doc:"Description of the item"`
	SellerItemID     string      `json:"sellerItemId" bt:"BT-155" doc:"Item number of the seller"`
	BuyerItemID      string      `json:"buyerItemId" bt:"BT-156" doc:"Item number of the buyer"`
	StandardID       ID          `json:"standardId" bt:"BT-157" doc:"Standard identifier of the item, e.g. a GTIN with scheme 0160"`
	Classifications  []ID        `json:"classifications" bt:"BT-158" doc:"Classifications of the item with their list, e.g. a code of eCl@ss"`
	OriginCountry    string      `json:"originCountry" bt:"BT-159" doc:"Country of origin"`
	Attributes       []Attribute `json:"attributes" bt:"BG-32" doc:"Attributes of the item"`
}

// Attribute is an attribute of an item (BG-32).
type Attribute struct {
	Name  string `json:"name" bt:"BT-160" doc:"Name of the attribute"`
	Value string `json:"value" bt:"BT-161" doc:"Value of the attribute"`
}
