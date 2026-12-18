// ARA 1536 Vehicle Transfer Checklist — core logic (stdlib only).
package main


import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type Item struct {
	Label    string `json:"label"`
	Required bool   `json:"required"`
	Done     bool   `json:"done"`
	Stage    string `json:"stage"`
}
type Input struct {
	ReferenceDate        string `json:"referenceDate"`
	SaleDate             string `json:"saleDate"`
	TransferDeadlineDays int    `json:"transferDeadlineDays"`
	Financed             bool   `json:"financed"`
	FinesPending         bool   `json:"finesPending"`
	Items                []Item `json:"items"`
}

func DemoInput() Input {
	var in Input
	_ = json.Unmarshal([]byte(DEMO_JSON), &in)
	return in
}

func Analyze(in Input) (Summary, error) {
	if len(in.Items) == 0 {
		return Summary{}, fmt.Errorf("no items")
	}
	if in.TransferDeadlineDays <= 0 {
		in.TransferDeadlineDays = 30
	}
	ref, err := time.Parse("2006-01-02", in.ReferenceDate)
	if err != nil {
		return Summary{}, fmt.Errorf("referenceDate must be YYYY-MM-DD")
	}
	sale, err := time.Parse("2006-01-02", in.SaleDate)
	if err != nil {
		return Summary{}, fmt.Errorf("saleDate must be YYYY-MM-DD")
	}
	deadline := sale.AddDate(0, 0, in.TransferDeadlineDays)
	daysLeft := int(deadline.Sub(ref).Hours() / 24)
	reqTotal, reqDone, done := 0, 0, 0
	rows := []Row{}
	for _, it := range in.Items {
		if it.Label == "" {
			return Summary{}, fmt.Errorf("item label required")
		}
		if it.Done {
			done++
		}
		st := "pending"
		if it.Done {
			st = "done"
		} else if it.Required {
			st = "missing"
		}
		kind := "optional"
		if it.Required {
			kind = "required"
			reqTotal++
			if it.Done {
				reqDone++
			}
		}
		rows = append(rows, Row{Name: it.Label, Detail: fmt.Sprintf("%s · %s", it.Stage, kind), Status: st, Value: boolVal(it.Done)})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Status == "missing" && rows[j].Status != "missing" })
	readiness := 0
	if reqTotal > 0 {
		readiness = reqDone * 100 / reqTotal
	}
	blockers := (reqTotal - reqDone)
	if in.Financed {
		blockers++
	}
	if in.FinesPending {
		blockers++
	}
	status := "in_progress"
	if reqDone == reqTotal && !in.Financed && !in.FinesPending {
		status = "ready"
	} else if daysLeft < 0 || (in.Financed && reqDone < reqTotal) {
		status = "blocked"
	}
	actions := []string{}
	if in.FinesPending {
		actions = append(actions, "clear_fines")
	}
	if in.Financed {
		actions = append(actions, "release_lien")
	}
	actions = append(actions, "book_inspection", "sign_at_notary", "notify_insurer")
	return Summary{
		Headline: fmt.Sprintf("%d%%", readiness), Status: status,
		Metrics: []Metric{
			{Label: "Required done", Value: fmt.Sprintf("%d/%d", reqDone, reqTotal)},
			{Label: "All items done", Value: fmt.Sprintf("%d/%d", done, len(in.Items))},
			{Label: "Transfer deadline", Value: deadline.Format("2006-01-02")},
			{Label: "Days left", Value: fmt.Sprintf("%d", daysLeft)},
			{Label: "Blockers", Value: fmt.Sprintf("%d", blockers)},
		},
		Rows: rows, Actions: actions,
	}, nil
}
func boolVal(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
