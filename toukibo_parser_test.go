package toukibo_parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/tychy/toukibo-parser/internal/toukibo"
	"gopkg.in/yaml.v3"
)

type TestData struct {
	HoujinNumber              string                         `yaml:"HoujinNumber"`
	HoujinKaku                string                         `yaml:"HoujinKaku"`
	HoujinName                string                         `yaml:"HoujinName"`
	HoujinAddress             string                         `yaml:"HoujinAddress"`
	HoujinExecutiveValues     []toukibo.HoujinExecutiveValue `yaml:"HoujinExecutiveValues"`
	HoujinExecutiveNames      []string                       `yaml:"HoujinExecutiveNames"`
	HoujinRepresentativeNames []string                       `yaml:"HoujinRepresentativeNames"`
	HoujinCapital             string                         `yaml:"HoujinCapital"`
	HoujinStock               string                         `yaml:"HoujinStock"`
	HoujinPreferredStock      []toukibo.HoujinPreferredStock `yaml:"HoujinPreferredStock"`
	HoujinCreatedAt           string                         `yaml:"HoujinCreatedAt"`
	HoujinBankruptedAt        string                         `yaml:"HoujinBankruptedAt"`
	HoujinDissolvedAt         string                         `yaml:"HoujinDissolvedAt"`
	HoujinClosedAt            string                         `yaml:"HoujinClosedAt"`
	HoujinContinuedAt         string                         `yaml:"HoujinContinuedAt"`
	IsClosed                  bool                           `yaml:"IsClosed"`
}

func BenchmarkMain(b *testing.B) {
	const testCount = 1000
	for i := 1; i <= testCount; i++ {
		pdfFileName := fmt.Sprintf("testdata/pdf/sample%d.pdf", i)
		_, err := ParseByPDFPath(pdfFileName)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func getTestSampleCount(t *testing.T) int {
	t.Helper()

	pdfFiles, err := filepath.Glob("testdata/pdf/sample*.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if len(pdfFiles) == 0 {
		t.Fatal("no sample PDFs found; run make get/sample")
	}

	value := os.Getenv("NUM_SAMPLE")
	if value == "" {
		return len(pdfFiles)
	}

	count, err := strconv.Atoi(value)
	if err != nil || count <= 0 {
		t.Fatalf("NUM_SAMPLE must be a positive integer: %q", value)
	}
	if count != len(pdfFiles) {
		t.Fatalf("NUM_SAMPLE (%d) does not match the number of sample PDFs (%d)", count, len(pdfFiles))
	}
	return count
}

func TestToukiboParser(t *testing.T) {
	testCount := getTestSampleCount(t)
	for i := 1; i <= testCount; i++ {
		t.Run(fmt.Sprintf("test%d", i), func(t *testing.T) {
			i := i
			t.Parallel()
			pdfFileName := fmt.Sprintf("testdata/pdf/sample%d.pdf", i)
			yamlFileName := fmt.Sprintf("testdata/yaml/sample%d.yaml", i)
			h, err := ParseByPDFPath(pdfFileName)
			if err != nil {
				t.Fatal(err)
			}

			td := loadTestData(t, yamlFileName)

			// check
			assertHoujinBasicInfo(t, h, td)
			assertHoujinExecutives(t, h, td)
			assertHoujinExecutiveNames(t, h, td)
			assertHoujinRepresentatives(t, h, td)
			assertHoujinCapital(t, h, td)
			assertHoujinStock(t, h, td)
			assertHoujinDates(t, h, td)
		})
	}
}

func loadTestData(t *testing.T, yamlFileName string) TestData {
	t.Helper()

	yamlContent, err := os.ReadFile(yamlFileName)
	if err != nil {
		t.Fatal(err)
	}
	td := TestData{}

	err = yaml.Unmarshal([]byte(yamlContent), &td)
	if err != nil {
		t.Fatal(err)
	}
	return td
}

func assertHoujinBasicInfo(t *testing.T, h *toukibo.Houjin, td TestData) {
	t.Helper()

	if h.GetHoujinNumber() != td.HoujinNumber {
		t.Fatalf("number is not match,\nwant : %s,\ngot  : %s,", td.HoujinNumber, h.GetHoujinNumber())
	}
	if h.GetHoujinKaku() != td.HoujinKaku {
		t.Fatalf("kaku is not match,\nwant : %s,\ngot  : %s,", td.HoujinKaku, h.GetHoujinKaku())
	}

	if h.GetHoujinName() != td.HoujinName {
		t.Fatalf("name is not match,\nwant : %s,\ngot  : %s,", td.HoujinName, h.GetHoujinName())
	}

	history := h.GetHoujinNameHistory()
	if h.GetHoujinName() != history[len(history)-1].Value {
		t.Fatalf("name is not match,\nwant : %s,\ngot  : %s,", td.HoujinName, history[0].Value)
	}

	if h.GetHoujinAddress() != td.HoujinAddress {
		t.Fatalf("address is not match,\nwant : %s,\ngot  : %s,", td.HoujinAddress, h.GetHoujinAddress())
	}
}

func assertHoujinExecutives(t *testing.T, h *toukibo.Houjin, td TestData) {
	t.Helper()

	execs, err := h.GetHoujinExecutives()
	if err != nil {
		t.Fatal(err)
	}

	if len(execs) != len(td.HoujinExecutiveValues) {
		t.Fatalf("executive count is not match,\nwant : %d,\ngot  : %d", len(td.HoujinExecutiveValues), len(execs))
	}
	assertRegisterAt := false
	for _, ev := range td.HoujinExecutiveValues {
		if ev.RegisterAt != "" {
			assertRegisterAt = true
			break
		}
	}
	for i, v := range execs {
		if v.Name != td.HoujinExecutiveValues[i].Name {
			t.Fatalf("executive name is not match,\nwant : %s,\ngot  : %s", td.HoujinExecutiveValues[i].Name, v.Name)
		}
		if v.Position != td.HoujinExecutiveValues[i].Position {
			t.Fatalf("executive position is not match,\nwant : %s,\ngot  : %s", td.HoujinExecutiveValues[i].Position, v.Position)
		}
		if assertRegisterAt && v.RegisterAt != td.HoujinExecutiveValues[i].RegisterAt {
			t.Fatalf("executive registerAt is not match,\nwant : %s,\ngot  : %s", td.HoujinExecutiveValues[i].RegisterAt, v.RegisterAt)
		}
	}
}

func assertHoujinExecutiveNames(t *testing.T, h *toukibo.Houjin, td TestData) {
	t.Helper()

	execNames, err := h.GetHoujinExecutiveNames()
	if err != nil {
		t.Fatal(err)
	}

	if len(execNames) != len(td.HoujinExecutiveNames) {
		t.Fatalf("executive name count is not match,\nwant : %d,\ngot  : %d", len(td.HoujinExecutiveNames), len(execNames))
	}
	for i, v := range execNames {
		if v != td.HoujinExecutiveNames[i] {
			t.Fatalf("executive name is not match,\nwant : %s,\ngot  : %s", td.HoujinExecutiveNames[i], v)
		}
	}
}

// Representatives / RepresentativeNames
func assertHoujinRepresentatives(t *testing.T, h *toukibo.Houjin, td TestData) {
	t.Helper()

	reps, err := h.GetHoujinRepresentatives()
	if err != nil {
		t.Fatal(err)
	}
	repNames, err := h.GetHoujinRepresentativeNames()
	if err != nil {
		t.Fatal(err)
	}
	if len(repNames) != len(td.HoujinRepresentativeNames) {
		t.Fatalf("representative name count is not match,\nwant : %d,\ngot  : %d", len(td.HoujinRepresentativeNames), len(repNames))
	}
	if len(reps) != len(repNames) {
		t.Fatalf("representative count is not match names,\nwant : %d,\ngot  : %d", len(repNames), len(reps))
	}
	for i, v := range repNames {
		if v != td.HoujinRepresentativeNames[i] {
			t.Fatalf("representative name is not match,\nwant : %s,\ngot  : %s", td.HoujinRepresentativeNames[i], v)
		}
		if reps[i].Name != v {
			t.Fatalf("representative object name is not match,\nwant : %s,\ngot  : %s", v, reps[i].Name)
		}
		if v != "" && reps[i].Position == "" {
			t.Fatalf("representative position is empty: %s", reps[i].Name)
		}
	}
}

func assertHoujinCapital(t *testing.T, h *toukibo.Houjin, td TestData) {
	t.Helper()

	if fmt.Sprint(h.GetHoujinCapital()) != td.HoujinCapital {
		t.Fatalf("capital is not match,\nwant : %s,\ngot  : %d,", td.HoujinCapital, h.GetHoujinCapital())
	}
}

func assertHoujinStock(t *testing.T, h *toukibo.Houjin, td TestData) {
	t.Helper()

	stock := h.GetHoujinStock()
	if stock.Sum() != 0 && stock.Total != stock.Sum() {
		t.Errorf("stock.Total != stock.Sum(), want: %d, got: %d, detail: %v", stock.Total, stock.Sum(), stock)
	}
	if fmt.Sprint(stock.Total) != td.HoujinStock {
		t.Fatalf("stock is not match,\nwant : %s,\ngot  : %d,", td.HoujinStock, stock.Total)
	}

	if len(stock.Preferred) != len(td.HoujinPreferredStock) {
		t.Fatalf("preferred stock count is not match,\nwant : %d,\ngot  : %d", len(td.HoujinPreferredStock), len(stock.Preferred))
	}
	for i, v := range stock.Preferred {
		if v.Type != td.HoujinPreferredStock[i].Type {
			t.Fatalf("preferred stock type is not match,\nwant : %s,\ngot  : %s", td.HoujinPreferredStock[i].Type, v.Type)
		}
		if v.Amount != td.HoujinPreferredStock[i].Amount {
			t.Fatalf("preferred stock amount is not match,\nwant : %d,\ngot  : %d", td.HoujinPreferredStock[i].Amount, v.Amount)
		}
	}
}

func assertHoujinDates(t *testing.T, h *toukibo.Houjin, td TestData) {
	t.Helper()

	if h.GetHoujinCreatedAt() != td.HoujinCreatedAt {
		t.Fatalf("created_at is not match,\nwant : %s,\ngot  : %s,", td.HoujinCreatedAt, h.GetHoujinCreatedAt())
	}

	if h.GetHoujinBankruptedAt() != td.HoujinBankruptedAt {
		t.Fatalf("bankrupted_at is not match,\nwant : %s,\ngot  : %s,", td.HoujinBankruptedAt, h.GetHoujinBankruptedAt())
	}

	if h.GetHoujinDissolvedAt() != td.HoujinDissolvedAt {
		t.Fatalf("dissolved_at is not match,\nwant : %s,\ngot  : %s,", td.HoujinDissolvedAt, h.GetHoujinDissolvedAt())
	}
	if h.GetHoujinContinuedAt() != td.HoujinContinuedAt {
		t.Fatalf("continued_at is not match,\nwant : %s,\ngot  : %s,", td.HoujinContinuedAt, h.GetHoujinContinuedAt())
	}
	if h.GetHoujinClosedAt() != td.HoujinClosedAt {
		t.Fatalf("closed_at is not match,\nwant : %s,\ngot  : %s,", td.HoujinClosedAt, h.GetHoujinClosedAt())
	}
	if h.IsClosedToukibo() != td.IsClosed {
		t.Fatalf("is_closed is not match,\nwant : %v,\ngot  : %v,", td.IsClosed, h.IsClosedToukibo())
	}
}

func TestBrokenToukibo(t *testing.T) {
	for i := 1; i <= 3; i++ {
		pdfFileName := fmt.Sprintf("testdata/broken/broken%d.pdf", i)
		content, err := GetContentByPDFPath(pdfFileName)
		if err != nil {
			t.Logf("broken%d.pdf: got error from GetContentByPDFPath: %v", i, err)
			continue
		}

		// If GetContentByPDFPath didn't return error, try parsing
		_, err = toukibo.Parse(content)
		if err == nil {
			t.Errorf("broken%d.pdf: expected error but got none, content length: %d", i, len(content))
		} else {
			t.Logf("broken%d.pdf: got expected error from Parse: %v", i, err)
		}
	}
}
