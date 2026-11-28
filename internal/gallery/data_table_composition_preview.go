package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

const paymentsSourceKey = "source-data-table"

type paymentFeature uint8

const (
	paymentFormat paymentFeature = 1 << iota
	paymentActions
	paymentPagination
	paymentSorting
	paymentFilter
	paymentVisibility
	paymentSelection
)

const paymentFull = paymentFormat | paymentActions | paymentPagination | paymentSorting | paymentFilter | paymentVisibility | paymentSelection

type paymentView struct {
	key, language string
	rows          []paymentPreviewRow
	features      paymentFeature
	legacy        bool
	reusable      bool
}

func (v paymentView) has(feature paymentFeature) bool { return v.features&feature != 0 }

func (v paymentView) word(c *ui.Context, key string) string {
	if v.language != "" {
		if word, ok := paymentTranslations[v.language][key]; ok {
			return word
		}
		return key
	}
	return tr(c, key)
}

func (v paymentView) status(c *ui.Context, row paymentPreviewRow) string {
	if !v.legacy && v.language == "" {
		return row.Status
	}
	switch row.Status {
	case "success":
		return v.word(c, "Success")
	case "processing":
		return v.word(c, "Processing")
	case "failed":
		return v.word(c, "Failed")
	case "pending":
		return v.word(c, "Pending")
	default:
		return row.Status
	}
}

func (v paymentView) amount(row paymentPreviewRow) string {
	if !v.has(paymentFormat) {
		return fmt.Sprintf("%g", row.Amount)
	}
	amount := fmt.Sprintf("%.2f", row.Amount)
	if v.language != "ar" && v.language != "he" {
		return "$" + amount
	}
	// The pinned RTL example formats USD with ar-SA in both RTL languages.
	return "\u200f" + strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9':
			return '٠' + r - '0'
		case r == '.':
			return '٫'
		}
		return r
	}, amount) + "\u00a0US$"
}

var paymentTranslations = map[string]map[string]string{
	"en": {"Filter emails…": "Filter emails...", "Filter payment emails": "Filter emails", "Select all payments on page": "Select all"},
	"ar": {
		"Filter emails…": "تصفية البريد الإلكتروني...", "Filter payment emails": "تصفية البريد الإلكتروني",
		"Columns": "الأعمدة", "Payment columns": "الأعمدة", "Status": "الحالة", "Email": "البريد الإلكتروني", "Amount": "المبلغ",
		"Actions": "الإجراءات", "Payment actions": "الإجراءات", "Payment selection": "اختيار الدفعات", "Copy payment ID": "نسخ معرف الدفع", "View customer": "عرض العميل",
		"View payment details": "عرض تفاصيل الدفع", "Select all payments on page": "تحديد الكل", "Select row": "تحديد الصف",
		"Open menu": "فتح القائمة", "Sort payment emails": "ترتيب البريد الإلكتروني", "No results.": "لا توجد نتائج.",
		"%d of %d row(s) selected.": "%d من %d صف(وف) محدد.", "Previous": "السابق", "Next": "التالي",
		"Previous payments page": "السابق", "Next payments page": "التالي", "Recent payments": "المدفوعات الأخيرة",
		"Success": "ناجح", "Processing": "قيد المعالجة", "Failed": "فشل", "Pending": "قيد الانتظار",
		"Copying payment ID…": "جارٍ نسخ معرف الدفع…", "Copied payment ID %s.": "تم نسخ معرف الدفع %s.",
		"Could not copy payment ID %s. Try again.": "تعذر نسخ معرف الدفع %s. حاول مرة أخرى.",
		"Customer contact":                         "معلومات اتصال العميل", "Payment details · ": "تفاصيل الدفع · ", "Close details": "إغلاق التفاصيل",
	},
	"he": {
		"Filter emails…": "סנן אימיילים...", "Filter payment emails": "סנן אימיילים",
		"Columns": "עמודות", "Payment columns": "עמודות", "Status": "סטטוס", "Email": "אימייל", "Amount": "סכום",
		"Actions": "פעולות", "Payment actions": "פעולות", "Payment selection": "בחירת תשלומים", "Copy payment ID": "העתק מזהה תשלום", "View customer": "צפה בלקוח",
		"View payment details": "צפה בפרטי תשלום", "Select all payments on page": "בחר הכל", "Select row": "בחר שורה",
		"Open menu": "פתח תפריט", "Sort payment emails": "מיין אימיילים", "No results.": "אין תוצאות.",
		"%d of %d row(s) selected.": "%d מתוך %d שורות נבחרו.", "Previous": "הקודם", "Next": "הבא",
		"Previous payments page": "הקודם", "Next payments page": "הבא", "Recent payments": "תשלומים אחרונים",
		"Success": "הצליח", "Processing": "מעבד", "Failed": "נכשל", "Pending": "ממתין",
		"Copying payment ID…": "מעתיק מזהה תשלום…", "Copied payment ID %s.": "מזהה התשלום %s הועתק.",
		"Could not copy payment ID %s. Try again.": "לא ניתן להעתיק את מזהה התשלום %s. נסה שוב.",
		"Customer contact":                         "פרטי הקשר של הלקוח", "Payment details · ": "פרטי תשלום · ", "Close details": "סגור פרטים",
	},
}

var paymentUsageRows = []paymentPreviewRow{{ID: "728ed52f", Status: "pending", Email: "m@example.com", Amount: 100}}

// The guide's API example leaves the remaining records to the caller. Include
// the original demos and local fixtures so the specified ten-row page can
// exercise next, previous, first and last.
var paymentTutorialRows = func() []paymentPreviewRow {
	rows := append([]paymentPreviewRow{}, paymentUsageRows...)
	rows = append(rows, paymentPreviewRows...)
	for i := 1; i <= 18; i++ {
		sample := paymentPreviewRows[(i-1)%len(paymentPreviewRows)]
		rows = append(rows, paymentPreviewRow{
			ID: fmt.Sprintf("sample-%02d", i), Email: fmt.Sprintf("sample%02d@example.com", i),
			Status: sample.Status, Amount: sample.Amount + float64(i),
		})
	}
	return rows
}()

var dataTableSourceOptions = []control.Option{
	{Value: "demo", Label: "Data Table demo (docs)"},
	{Value: "basic", Label: "Basic Data Table (docs)"},
	{Value: "format", Label: "Data Table Cell Formatting (docs)"},
	{Value: "actions", Label: "Data Table Row Actions (docs)"},
	{Value: "pagination", Label: "Data Table Pagination (docs)"},
	{Value: "sorting", Label: "Data Table Sorting (docs)"},
	{Value: "filtering", Label: "Data Table Filtering (docs)"},
	{Value: "visibility", Label: "Data Table Visibility (docs)"},
	{Value: "selection", Label: "Data Table Row Selection (docs)"},
	{Value: "reusable", Label: "Data Table Reusable Components (docs)"},
	{Value: "rtl", Label: "Translated Data Table"},
}

var paymentTutorialFeatures = map[string]paymentFeature{
	"basic": 0, "format": paymentFormat, "actions": paymentFormat | paymentActions,
	"pagination": paymentFormat | paymentActions | paymentPagination,
	"sorting":    paymentFormat | paymentActions | paymentPagination | paymentSorting,
	"filtering":  paymentFormat | paymentActions | paymentPagination | paymentSorting | paymentFilter,
	"visibility": paymentFull &^ paymentSelection,
	"selection":  paymentFull,
	"reusable":   paymentFull,
}

type dataTableCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*paymentsPreviewState
}

func (p *dataTableCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool, demo *paymentsPreviewState) {
	p.sourceRecipePicker.view(c, host, native, paymentsSourceKey, "Data Table compositions", "Data Table configuration", "Data Table language", dataTableSourceOptions, func(child *ui.Context) {
		if p.recipe == "demo" {
			ui.Column(child).FillWidth().MinWidth(0).Gap(16).Role(ui.RoleGroup).Label(tr(child, "Payments example")).Children(func() {
				paymentsHeading(child)
				demo.draw(child, host, native, legacyPaymentView)
			})
			return
		}
		if p.drafts == nil {
			p.drafts = make(map[string]*paymentsPreviewState)
		}
		draft := p.drafts[p.recipe]
		if draft == nil {
			draft = &paymentsPreviewState{}
			p.drafts[p.recipe] = draft
		}
		spec := paymentView{key: paymentMenuPrefix + p.recipe + "-", features: paymentTutorialFeatures[p.recipe], rows: paymentUsageRows, reusable: p.recipe == "reusable"}
		if spec.has(paymentPagination) {
			spec.rows = paymentTutorialRows
		}
		if p.recipe == "rtl" {
			spec.features, spec.rows, spec.language = paymentFull, paymentPreviewRows, p.language
		}
		ui.Column(child).FillWidth().MinWidth(0).Gap(16).Children(func() { draft.draw(child, host, native, spec) })
	})
}

func paymentsHeading(c *ui.Context) {
	display.Typography(c, tr(c, "Payments"), display.H3)
}
