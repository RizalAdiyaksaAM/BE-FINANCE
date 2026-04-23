package domain

// COA Labels — static reference data for FE

type COACodeSegment struct {
	Name        string `json:"name"`
	Length      int    `json:"length"`
	Description string `json:"description"`
}

type COASubGroup2Item struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type COASubGroup1Item struct {
	Code    string             `json:"code"`
	Name    string             `json:"name"`
	Details []COASubGroup2Item `json:"details"`
}

type COAAccountGroupItem struct {
	Code           int                `json:"code"`
	Name           string             `json:"name"`
	ReportPosition string             `json:"report_position"`
	PositionCode   int                `json:"position_code"`
	SubGroups      []COASubGroup1Item `json:"sub_groups"`
}

type COACodeFormat struct {
	TotalDigits int              `json:"total_digits"`
	Segments    []COACodeSegment `json:"segments"`
}

type COALabelsResponse struct {
	CodeFormat    COACodeFormat         `json:"code_format"`
	AccountGroups []COAAccountGroupItem `json:"account_groups"`
}

// BuildCOALabels returns the static label structure
func BuildCOALabels() *COALabelsResponse {
	return &COALabelsResponse{
		CodeFormat: COACodeFormat{
			TotalDigits: 9,
			Segments: []COACodeSegment{
				{Name: "group", Length: 1, Description: "Kelompok utama (1-8)"},
				{Name: "sub_group_1", Length: 2, Description: "Sub kelompok"},
				{Name: "sub_group_2", Length: 2, Description: "Detail kelompok"},
				{Name: "sub_group_3", Length: 3, Description: "Urutan akun (auto-increment)"},
				{Name: "position", Length: 1, Description: "Posisi laporan (1=Neraca, 2=Laba Rugi) - otomatis"},
			},
		},
		AccountGroups: []COAAccountGroupItem{
			{
				Code: 1, Name: "AKTIVA",
				ReportPosition: ReportBalanceSheet, PositionCode: 1,
				SubGroups: []COASubGroup1Item{
					{Code: "01", Name: "Aset Lancar", Details: []COASubGroup2Item{
						{Code: "01", Name: "Kas dan Setara Kas"},
						{Code: "02", Name: "Piutang Usaha"},
						{Code: "03", Name: "Pekerjaan dlm Proses"},
						{Code: "04", Name: "Persediaan"},
						{Code: "05", Name: "Biaya Dibayar Dimuka"},
						{Code: "06", Name: "Pajak Dibayar Dimuka"},
					}},
					{Code: "02", Name: "Aset Tetap", Details: []COASubGroup2Item{}},
					{Code: "03", Name: "Aset Lain Lain", Details: []COASubGroup2Item{}},
				},
			},
			{
				Code: 2, Name: "PASIVA HUTANG",
				ReportPosition: ReportBalanceSheet, PositionCode: 1,
				SubGroups: []COASubGroup1Item{
					{Code: "01", Name: "Hutang Jangka Pendek", Details: []COASubGroup2Item{}},
					{Code: "02", Name: "Hutang Jangka Panjang", Details: []COASubGroup2Item{}},
				},
			},
			{
				Code: 3, Name: "PASIVA MODAL",
				ReportPosition: ReportBalanceSheet, PositionCode: 1,
				SubGroups: []COASubGroup1Item{
					{Code: "01", Name: "Modal", Details: []COASubGroup2Item{}},
					{Code: "02", Name: "Laba Ditahan", Details: []COASubGroup2Item{}},
					{Code: "03", Name: "Laba Tahun Berjalan", Details: []COASubGroup2Item{}},
					{Code: "04", Name: "Deviden/Prive", Details: []COASubGroup2Item{}},
				},
			},
			{
				Code: 4, Name: "PENDAPATAN",
				ReportPosition: ReportIncomeStatement, PositionCode: 2,
				SubGroups: []COASubGroup1Item{
					{Code: "01", Name: "Pendapatan", Details: []COASubGroup2Item{}},
					{Code: "02", Name: "Return", Details: []COASubGroup2Item{}},
					{Code: "03", Name: "Discount", Details: []COASubGroup2Item{}},
				},
			},
			{
				Code: 5, Name: "BIAYA ATAS PENDAPATAN",
				ReportPosition: ReportIncomeStatement, PositionCode: 2,
				SubGroups: []COASubGroup1Item{
					{Code: "01", Name: "Biaya Langsung", Details: []COASubGroup2Item{}},
					{Code: "02", Name: "Biaya Tidak Langsung", Details: []COASubGroup2Item{}},
				},
			},
			{
				Code: 6, Name: "BIAYA ADMINISTRASI DAN UMUM",
				ReportPosition: ReportIncomeStatement, PositionCode: 2,
				SubGroups: []COASubGroup1Item{
					{Code: "01", Name: "Beban Gaji & Tunjangan", Details: []COASubGroup2Item{}},
					{Code: "02", Name: "Beban ATK", Details: []COASubGroup2Item{
						{Code: "01", Name: "Dinas dlm Kota"},
						{Code: "02", Name: "Dinas Luar Kota"},
					}},
					{Code: "03", Name: "Beban Rumah Tangga Kantor", Details: []COASubGroup2Item{}},
					{Code: "04", Name: "Beban Pendidikan & Pelatihan", Details: []COASubGroup2Item{}},
					{Code: "05", Name: "Biaya Perjalanan Dinas", Details: []COASubGroup2Item{
						{Code: "01", Name: "Dinas dlm Kota"},
						{Code: "02", Name: "Dinas Luar Kota"},
					}},
					{Code: "06", Name: "Beban Listrik, Air, Telp & Internet", Details: []COASubGroup2Item{}},
					{Code: "07", Name: "Beban Sewa", Details: []COASubGroup2Item{}},
					{Code: "08", Name: "Beban Perlengkapan", Details: []COASubGroup2Item{}},
					{Code: "09", Name: "Beban Pemasaran / Iklan", Details: []COASubGroup2Item{}},
					{Code: "10", Name: "Beban Penyusutan Aset", Details: []COASubGroup2Item{}},
					{Code: "11", Name: "Beban Pemeliharaan & Perbaikan", Details: []COASubGroup2Item{}},
					{Code: "12", Name: "Beban Perijinan", Details: []COASubGroup2Item{}},
					{Code: "13", Name: "Beban Lain Lain", Details: []COASubGroup2Item{}},
				},
			},
			{
				Code: 7, Name: "PENDAPATAN LAIN LAIN",
				ReportPosition: ReportIncomeStatement, PositionCode: 2,
				SubGroups: []COASubGroup1Item{},
			},
			{
				Code: 8, Name: "BIAYA LAIN LAIN",
				ReportPosition: ReportIncomeStatement, PositionCode: 2,
				SubGroups: []COASubGroup1Item{},
			},
		},
	}
}
