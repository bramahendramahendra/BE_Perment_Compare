package structure

type DataResponse interface{}

type Response struct {
	Response interface{}
}

type ErrorDesc struct {
	ErrorDesc string
}

type ResponseNil struct {
	ErrorCode    string
	ResponseCode string
	ResponseDesc string
}

type Token struct {
	ErrorCode    string
	ResponseCode string
	ResponseDesc string
	Token        string
	ResponseData interface{}
}

type Data struct {
	ErrorCode    string
	ResponseCode string
	ResponseDesc string
	ResponseData interface{}
}

type DataAll struct {
	ErrorCode     string
	ResponseCode  string
	ResponseDesc  string
	ResponseCount int
	ResponseData  interface{}
}

type DataStatus struct {
	IdStatus	int
	StatusDesc	string
}

type DataStatuss []DataStatus

type DataKeteranganProject struct {
	IdKeterangan	string
	Deskripsi		string
}

type DataKeteranganProjects [] DataKeteranganProject 

type User struct {
	PERNR			string
	SNAME			string
	JGPG			string
	ESELON			string
	WERKS			string
	WERKS_TX		string
	BTRTL			string
	BTRTL_TX		string
	KOSTL			string
	KOSTL_TX		string
	ORGEH			string
	ORGEH_TX		string
	STELL			string
	STELL_TX		string
	PLANS			string
	PLANS_TX		string
	HILFM			string
	HTEXT			string
	BRANCH			string
	MAINBR			string
	IS_PEMIMPIN		string
	ADMIN_LEVEL		string
	ORGEH_PGS		string
	ORGEH_PGS_TX	string
	PLANS_PGS		string
	PLANS_PGS_TX	string
	BRANCH_PGS		string
	HILFM_PGS		string
	HTEXT_PGS		string
	TIPE_UKER		string
	REKENING		string
	NPWP			string
	REGION			string
	RGDESC			string
	BRDESC			string
	MBDESC			string
}

type Users []User

type Kpi struct {
	IdPengajuan				string
	Tahun					string
	Triwulan				string
	Kostl					string
	Kostl_tx				string
	Orgeh					string
	Orgeh_tx				string
	Entry_user 				string
	Entry_name 				string
	Entry_time				string
	Approval_posisi			string
	Approval_list			string
	Status					string
	StatusDesc				string
	EntryUserRealisasi  	string
	EntryNameRealisasi  	string
	EntryTimeRealisasi  	string
	ApprovalListRealisasi 	string
	CatatanTolakan			string
	TotalBobot				string
	TotalPencapaian			string
	TotalBobotPengurang      string
	TotalPencapaianPost      string
	EntryUserValidasi  		string
	EntryNameValidasi  		string
	EntryTimeValidasi  		string
	ApprovalListValidasi 	string
	LampiranValidasi		string
	QualifierOverallValidasi string
	KpiDetail 				KpiDetails
	ChallengeDetail       ChallengeDetails
	MethodDetail          MethodDetails
}

type Kpis []Kpi

type KpiDetail struct {
	IdPengajuan				string
	IdDetail				string
	Tahun					string
	Triwulan				string
	IdKpi					string
	Kpi						string
	Rumus					string
	IdPerspektif			string
	Perspektif 				string
	IdKeteranganProject 	string
	KeteranganProject 		string
	LampiranFile			string
	KpiSubDetail 		KpiSubDetails
}

type KpiDetails []KpiDetail

type KpiSubDetail struct {
	IdPengajuan						string
	IdDetail						string
	IdSubDetail						string
	Tahun							string
	Triwulan						string
	IdKpi							string
	Kpi								string
	Rumus							string
	Otomatis						string
	Bobot							string
	Capping							string
	TargetTriwulan					string
	TargetKuantitatifTriwulan		string
	TargetTahunan					string
	TargetKuantitatifTahunan		string
	Realisasi						string
	RealisasiKuantitatif			string
	RealisasiKeterangan				string
	RealisasiValidated				string
	RealisasiKuantitatifValidated	string
	ValidasiKeterangan				string
	Pencapaian						string
	Skor							string
	DeskripsiGlossary               string
	ItemQualifier                   string
	DeskripsiQualifier              string
	TargetQualifier                 string
	IdKeteranganProject             string
	KeteranganProject                string
	IdQualifier                     string
	RealisasiQualifier            	string
	RealisasiKuantitatifQualifier 	string
	PencapaianQualifierValidated     string
	PencapaianPostQualifierValidated string
}

type KpiSubDetails []KpiSubDetail

type Menu struct {
	Menu_id 		string
	Menu_parent 	string
	Menu_icon 		string
	Menu_title 		string
	Menu_link 		string
	Level_user 		string
}

type Menus []Menu

type ResponseMenu struct {
	ErrorCode     	string
	ResponseCode	string
	ResponseDesc	string
	ResponseData	Menus
}

type DataPerspektif struct {
	IdPerspektif	string
	Perspektif		string
}

type DataPerspektifs []DataPerspektif

type DataDivisi struct {
	KOSTL		string
	KOSTL_TX	string
}

type DataDivisis []DataDivisi

type DataItemKpi struct {
	Id_kpi	string
	Kpi		string
	Rumus	string
}

type DataItemKpis []DataItemKpi

type Notif struct {
	IdNotif		string
	KeyNotif		string
	DescNotif		string
	UserPengirim	string
	UserPenerima	string
	EntryDate		string
	JenisNotif		string
	Status			string
}

type Notifs []Notif

type PeriodeRealisasi struct {
	Tgl_awal		string
	Tgl_akhir		string
	User_updated	string
	Date_updated	string
}

type IndikatorPencapaian struct {
	IndikatorWarna	string
	IndikatorValue	float64
}
type IndikatorPencapaians []IndikatorPencapaian

type KpiQualifierOverall struct {
	IdKpiQualifier  int
	Kpi_qualifier   string
	Parameter       string
	Deskripsi       string
	Bobot_pengurang int
	Tahun           string
}

type KpiQualifierOveralls []KpiQualifierOverall

type ChallengeDetail struct {
	IdPengajuan        string
	IdDetailChallenge  string
	Tahun              string
	Triwulan           string
	NamaChallenge      string
	DeskripsiChallenge string
	RealisasiChallenge string
	LampiranEvidence   string
}

type ChallengeDetails []ChallengeDetail

type MethodDetail struct {
	IdPengajuan      string
	IdDetailMethod   string
	Tahun            string
	Triwulan         string
	NamaMethod       string
	DeskripsiMethod  string
	RealisasiMethod  string
	LampiranEvidence string
}

type MethodDetails []MethodDetail

type MethodUse struct {
	IdMethodUse 		string
	NamaMethod 			string
	DescMethod 			string
	Tahun               string
	Triwulan            string
	EntryUser 			string
	EntryName 			string
	EntryTime 			string
}

type MethodUses [] MethodUse

type Challenge struct {
	IdChallenge 		string
	NamaChallenge 		string
	DescChallenge 		string
	Tahun               string
	Triwulan            string
	EntryUser 			string
	EntryName 			string
	EntryTime 			string
}

type Challenges [] Challenge

type KpiQualifierDivisi struct {
	IdMstDivisi 		string
	Kostl 				string 
	KostlTx				string
	Tahun				string
	EntryUser 			string
	EntryName 			string
	EntryTime 			string
	DataQualifier 		KpiQualifierOveralls
}

type KpiQualifierDivisis [] KpiQualifierDivisi

