package main

const DEMO_JSON = "{\"referenceDate\": \"2026-12-18\", \"saleDate\": \"2026-12-10\", \"transferDeadlineDays\": 30, \"financed\": true, \"finesPending\": true, \"items\": [{\"label\": \"CRV / title document\", \"required\": true, \"done\": true, \"stage\": \"documents\"}, {\"label\": \"Buyer ID and proof of address\", \"required\": true, \"done\": true, \"stage\": \"documents\"}, {\"label\": \"Lien release letter\", \"required\": true, \"done\": false, \"stage\": \"finance\"}, {\"label\": \"Inspection report\", \"required\": true, \"done\": false, \"stage\": \"inspection\"}, {\"label\": \"Spare key and manual\", \"required\": false, \"done\": true, \"stage\": \"handover\"}, {\"label\": \"Service history folder\", \"required\": false, \"done\": false, \"stage\": \"handover\"}]}"


type Metric struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
type Row struct {
	Name   string  `json:"name"`
	Detail string  `json:"detail"`
	Status string  `json:"status"`
	Value  float64 `json:"value"`
}
type Summary struct {
	Headline string   `json:"headline"`
	Status   string   `json:"status"`
	Metrics  []Metric `json:"metrics"`
	Rows     []Row    `json:"rows"`
	Actions  []string `json:"actions"`
}
