package controllers

import (
	// "fmt"
	// "strings"
	"encoding/json"
    "net/http"
    models "api/briperment/models"
    srv "api/briperment/service"
    st "api/briperment/struct"
	"github.com/labstack/echo"
)



// func GetKpiDetailAll(c echo.Context) error {
// 	var dataResponse	st.DataResponse
// 	var request			map[string]interface{}
// 	var input 			map[string]interface{}

// 	if c.FormValue("REQUEST") != "" {
// 		request				= map[string]interface{}{}
// 		request["REQUEST"]	= c.FormValue("REQUEST")
// 		jsonMap := make(map[string]interface{})
// 		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
// 		if err == nil {
// 			input	= map[string]interface{}{}
// 			for k, v := range jsonMap {
// 				input[k] = v
// 			}
// 			input["User"] = c.Request().Header.Get("User")
			
// 			var mandatory_input []string
// 			mandatory_input = append(mandatory_input,"IdPengajuan")
// 			// set mandatory input
			
// 			cek_mandatory := 0
// 			for _, val := range mandatory_input {
// 				if input[val] == "" {
// 					cek_mandatory++
// 				}
// 			}

// 			if cek_mandatory == 0 {		
				
// 				Datas, count, errorCode, err, errs := models.GetKpiDetailAll(input)
// 				if err != nil {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil{
// 							ErrorCode		: "ER-001",
// 							ResponseCode 	: errorCode,
// 							ResponseDesc	: err.Error()+ " - "+errs.Error(),
// 						},
// 					}
// 				} else {
// 					dataResponse = st.Response {
// 						Response : st.DataAll {
// 							ErrorCode 		: "ES-000",
// 							ResponseCode 	: "000",
// 							ResponseDesc	: "Success",
// 							ResponseCount	: count,
// 							ResponseData	: Datas,
// 						},
// 					}
// 				}
// 			} else {
// 				dataResponse = st.Response {
// 					Response : st.ResponseNil{
// 						ErrorCode		: "ER-001",
// 						ResponseCode 	: "001",
// 						ResponseDesc	: "Invalid Data",
// 					},
// 				}
// 			}
// 		} else {
// 			dataResponse = st.Response {
// 				Response : st.ResponseNil{
// 					ErrorCode		: "ER-001",
// 					ResponseCode 	: "001",
// 					ResponseDesc	: "Invalid Data",
// 				},
// 			}
// 		}
// 	} else {
// 		dataResponse = st.Response {
// 			Response : st.ResponseNil{
// 				ErrorCode		: "ER-001",
// 				ResponseCode 	: "001",
// 				ResponseDesc	: "Invalid Data",
// 			},
// 		}
// 	}
// 	response, _ := json.Marshal(dataResponse)

// 	// create log auditrail
// 	req, _ := json.Marshal(request)
// 	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "GetKpiDetailAll", string(req), string(response), "")
// 	// create log auditrail

// 	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
// }

func BackupUpdateKPI(c echo.Context) error {
	var dataResponse 	st.DataResponse
	var request			map[string]interface{}
	var input 			map[string]interface{}
	//username dan password harus ada di header request
	if c.FormValue("REQUEST") != "" {
		request				= map[string]interface{}{}
		request["REQUEST"]	= c.FormValue("REQUEST")
		jsonMap := make(map[string]interface{})
		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
		if err == nil {
			input	= map[string]interface{}{}
			for k, v := range jsonMap {
				input[k] = v
			}
			input["User"] = c.Request().Header.Get("User")

			// set mandatory input
			var mandatory_input []string
			mandatory_input = append(mandatory_input,"IdPengajuan")
			mandatory_input = append(mandatory_input,"EntryName")
			mandatory_input = append(mandatory_input,"ApprovalPosisi")
			mandatory_input = append(mandatory_input,"ApprovalList")
			mandatory_input = append(mandatory_input,"DataKPI")
			// set mandatory input
			
			cek_mandatory := 0
			for _, val := range mandatory_input {
				if input[val] == "" || input[val] == nil {
					cek_mandatory++
				}
			}
			
			if cek_mandatory == 0 {

				err := models.UpdateKPI(input)

				if err == nil {
					dataResponse = st.Response {
						Response : st.ResponseNil {
							ErrorCode 		: "ES-000",
							ResponseCode 	: "000",
							ResponseDesc	: "Success",
						},
					}
				} else {
					dataResponse = st.Response {
						Response : st.ResponseNil{
							ErrorCode		: "ER-004",
							ResponseCode 	: "004",
							ResponseDesc	: err.Error(),
						},
					}
				}
			} else {
				dataResponse = st.Response {
					Response : st.ResponseNil{
						ErrorCode		: "ER-001",
						ResponseCode 	: "001",
						ResponseDesc	: "Invalid Data",
					},
				}
			}
		} else {
			dataResponse = st.Response {
				Response : st.ResponseNil{
					ErrorCode		: "ER-001",
					ResponseCode 	: "001",
					ResponseDesc	: "Invalid Data",
				},
			}
		}
	} else {
		dataResponse = st.Response {
			Response : st.ResponseNil{
				ErrorCode		: "ER-001",
				ResponseCode 	: "001",
				ResponseDesc	: "Invalid Data",
			},
		}
	}

	response, _ := json.Marshal(dataResponse)

	// create log auditrail
	req, _ := json.Marshal(request)
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "InsertKPI", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func UpdateKPITolakan(c echo.Context) error {
	var dataResponse 	st.DataResponse
	var request			map[string]interface{}
	var input 			map[string]interface{}
	//username dan password harus ada di header request
	if c.FormValue("REQUEST") != "" {
		request				= map[string]interface{}{}
		request["REQUEST"]	= c.FormValue("REQUEST")
		jsonMap := make(map[string]interface{})
		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
		if err == nil {
			input	= map[string]interface{}{}
			for k, v := range jsonMap {
				input[k] = v
			}
			input["User"] = c.Request().Header.Get("User")

			// set mandatory input
			var mandatory_input []string
			mandatory_input = append(mandatory_input,"Tahun")
			mandatory_input = append(mandatory_input,"Triwulan")
			mandatory_input = append(mandatory_input,"Kostl")
			mandatory_input = append(mandatory_input,"KostlTx")
			mandatory_input = append(mandatory_input,"EntryName")
			mandatory_input = append(mandatory_input,"ApprovalPosisi")
			mandatory_input = append(mandatory_input,"ApprovalList")
			mandatory_input = append(mandatory_input,"DataKPI")
			// set mandatory input
			
			cek_mandatory := 0
			for _, val := range mandatory_input {
				if input[val] == "" || input[val] == nil {
					cek_mandatory++
				}
			}
			
			if cek_mandatory == 0 {

				err := models.InsertKPI(input)

				if err == nil {
					dataResponse = st.Response {
						Response : st.ResponseNil {
							ErrorCode 		: "ES-000",
							ResponseCode 	: "000",
							ResponseDesc	: "Success",
						},
					}
				} else {
					dataResponse = st.Response {
						Response : st.ResponseNil{
							ErrorCode		: "ER-004",
							ResponseCode 	: "004",
							ResponseDesc	: err.Error(),
						},
					}
				}
			} else {
				dataResponse = st.Response {
					Response : st.ResponseNil{
						ErrorCode		: "ER-001",
						ResponseCode 	: "001",
						ResponseDesc	: "Invalid Data",
					},
				}
			}
		} else {
			dataResponse = st.Response {
				Response : st.ResponseNil{
					ErrorCode		: "ER-001",
					ResponseCode 	: "001",
					ResponseDesc	: "Invalid Data",
				},
			}
		}
	} else {
		dataResponse = st.Response {
			Response : st.ResponseNil{
				ErrorCode		: "ER-001",
				ResponseCode 	: "001",
				ResponseDesc	: "Invalid Data",
			},
		}
	}

	response, _ := json.Marshal(dataResponse)

	// create log auditrail
	req, _ := json.Marshal(request)
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "UpdateKPITolakan", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

func GetRealisasi(c echo.Context) error {
	var dataResponse	st.DataResponse
	var request			map[string]interface{}
	var input 			map[string]interface{}

	if c.FormValue("REQUEST") != "" {
		request				= map[string]interface{}{}
		request["REQUEST"]	= c.FormValue("REQUEST")
		jsonMap := make(map[string]interface{})
		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
		if err == nil {
			input	= map[string]interface{}{}
			for k, v := range jsonMap {
				input[k] = v
			}
			input["User"] = c.Request().Header.Get("User")
			
			var mandatory_input []string
			mandatory_input = append(mandatory_input,"Tahun")
			mandatory_input = append(mandatory_input,"Triwulan")
			mandatory_input = append(mandatory_input,"Id_kpi")
			// set mandatory input
			
			cek_mandatory := 0
			for _, val := range mandatory_input {
				if input[val] == "" {
					cek_mandatory++
				}
			}

			if cek_mandatory == 0 {		
				
				Data, err := srv.GetDataKPI(input)
				if err != nil {
					dataResponse = st.Response {
						Response : st.ResponseNil{
							ErrorCode		: "ER-099",
							ResponseCode 	: "001",
							ResponseDesc	: err.Error(),
						},
					}
				} else {
					dataResponse = st.Response {
						Response : st.DataAll {
							ErrorCode 		: "ES-000",
							ResponseCode 	: "000",
							ResponseDesc	: "Success",
							ResponseCount	: 1,
							ResponseData	: Data,
						},
					}
				}
			} else {
				dataResponse = st.Response {
					Response : st.ResponseNil{
						ErrorCode		: "ER-001",
						ResponseCode 	: "001",
						ResponseDesc	: "Invalid Data",
					},
				}
			}
		} else {
			dataResponse = st.Response {
				Response : st.ResponseNil{
					ErrorCode		: "ER-001",
					ResponseCode 	: "001",
					ResponseDesc	: "Invalid Data",
				},
			}
		}
	} else {
		dataResponse = st.Response {
			Response : st.ResponseNil{
				ErrorCode		: "ER-001",
				ResponseCode 	: "001",
				ResponseDesc	: "Invalid Data",
			},
		}
	}
	response, _ := json.Marshal(dataResponse)

	// create log auditrail
	req, _ := json.Marshal(request)
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "GetRealisasi", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}

// func ApprovalRealisasi(c echo.Context) error {
// 	var dataResponse 	st.DataResponse
// 	var request			map[string]interface{}
// 	var input 			map[string]interface{}

// 	if c.FormValue("REQUEST") != "" {
// 		request				= map[string]interface{}{}
// 		request["REQUEST"]	= c.FormValue("REQUEST")
// 		jsonMap := make(map[string]interface{})
// 		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
// 		if err == nil {
// 			input	= map[string]interface{}{}
// 			for k, v := range jsonMap {
// 				input[k] = v
// 			}
// 			input["User"] = c.Request().Header.Get("User")

// 			// set mandatory input
// 			var mandatory_input []string
// 			mandatory_input = append(mandatory_input,"IdPengajuan")
// 			mandatory_input = append(mandatory_input,"Status")
// 			mandatory_input = append(mandatory_input,"ApprovalList")
// 			// set mandatory input
			
// 			cek_mandatory := 0
// 			for _, val := range mandatory_input {
// 				if input[val] == "" || input[val] == nil {
// 					cek_mandatory++
// 				}
// 			}
			
// 			if cek_mandatory == 0 {
// 				err := models.ApprovalRealisasi(input)

// 				if err == nil {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil {
// 							ErrorCode 		: "ES-000",
// 							ResponseCode 	: "000",
// 							ResponseDesc	: "Success",
// 						},
// 					}
// 				} else {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil{
// 							ErrorCode		: "ER-004",
// 							ResponseCode 	: "004",
// 							ResponseDesc	: err.Error(),
// 						},
// 					}
// 				}
// 			} else {
// 				dataResponse = st.Response {
// 					Response : st.ResponseNil{
// 						ErrorCode		: "ER-001",
// 						ResponseCode 	: "001",
// 						ResponseDesc	: "Invalid Data*",
// 					},
// 				}
// 			}
// 		} else {
// 			dataResponse = st.Response {
// 				Response : st.ResponseNil{
// 					ErrorCode		: "ER-001",
// 					ResponseCode 	: "001",
// 					ResponseDesc	: "Invalid Data**",
// 				},
// 			}
// 		}
// 	} else {
// 		dataResponse = st.Response {
// 			Response : st.ResponseNil{
// 				ErrorCode		: "ER-001",
// 				ResponseCode 	: "001",
// 				ResponseDesc	: "Invalid Data***",
// 			},
// 		}
// 	}

// 	response, _ := json.Marshal(dataResponse)

// 	// create log auditrail
// 	req, _ := json.Marshal(request)
// 	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "ApprovalRealisasi", string(req), string(response), "")
// 	// create log auditrail

// 	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
// }

// func InputRealisasi(c echo.Context) error {
// 	var dataResponse 	st.DataResponse
// 	var request			map[string]interface{}
// 	var input 			map[string]interface{}
// 	//username dan password harus ada di header request
// 	if c.FormValue("REQUEST") != "" {
// 		request				= map[string]interface{}{}
// 		request["REQUEST"]	= c.FormValue("REQUEST")
// 		jsonMap := make(map[string]interface{})
// 		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
// 		if err == nil {
// 			input	= map[string]interface{}{}
// 			for k, v := range jsonMap {
// 				input[k] = v
// 			}
// 			input["User"] = c.Request().Header.Get("User")

// 			// set mandatory input
// 			var mandatory_input []string
// 			mandatory_input = append(mandatory_input,"IdPengajuan")
// 			mandatory_input = append(mandatory_input,"EntryName")
// 			mandatory_input = append(mandatory_input,"ApprovalPosisi")
// 			mandatory_input = append(mandatory_input,"ApprovalListRealisasi")
// 			mandatory_input = append(mandatory_input,"LampiranRealisasi")
// 			mandatory_input = append(mandatory_input,"DataRealisasi")
// 			// set mandatory input
			
// 			cek_mandatory := 0
// 			for _, val := range mandatory_input {
// 				if input[val] == "" || input[val] == nil {
// 					cek_mandatory++
// 				}
// 			}
			
// 			if cek_mandatory == 0 {

// 				err := models.InputRealisasi(input)

// 				if err == nil {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil {
// 							ErrorCode 		: "ES-000",
// 							ResponseCode 	: "000",
// 							ResponseDesc	: "Success",
// 						},
// 					}
// 				} else {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil{
// 							ErrorCode		: "ER-004",
// 							ResponseCode 	: "004",
// 							ResponseDesc	: err.Error(),
// 						},
// 					}
// 				}
// 			} else {
// 				dataResponse = st.Response {
// 					Response : st.ResponseNil{
// 						ErrorCode		: "ER-001",
// 						ResponseCode 	: "001",
// 						ResponseDesc	: "Invalid Data",
// 					},
// 				}
// 			}
// 		} else {
// 			dataResponse = st.Response {
// 				Response : st.ResponseNil{
// 					ErrorCode		: "ER-001",
// 					ResponseCode 	: "001",
// 					ResponseDesc	: "Invalid Data",
// 				},
// 			}
// 		}
// 	} else {
// 		dataResponse = st.Response {
// 			Response : st.ResponseNil{
// 				ErrorCode		: "ER-001",
// 				ResponseCode 	: "001",
// 				ResponseDesc	: "Invalid Data",
// 			},
// 		}
// 	}

// 	response, _ := json.Marshal(dataResponse)

// 	// create log auditrail
// 	req, _ := json.Marshal(request)
// 	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "InputRealisasi", string(req), string(response), "")
// 	// create log auditrail

// 	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
// }

// func InputValidasi(c echo.Context) error {
// 	var dataResponse 	st.DataResponse
// 	var request			map[string]interface{}
// 	var input 			map[string]interface{}
// 	//username dan password harus ada di header request
// 	if c.FormValue("REQUEST") != "" {
// 		request				= map[string]interface{}{}
// 		request["REQUEST"]	= c.FormValue("REQUEST")
// 		jsonMap := make(map[string]interface{})
// 		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
// 		if err == nil {
// 			input	= map[string]interface{}{}
// 			for k, v := range jsonMap {
// 				input[k] = v
// 			}
// 			input["User"] = c.Request().Header.Get("User")

// 			// set mandatory input
// 			var mandatory_input []string
// 			mandatory_input = append(mandatory_input,"IdPengajuan")
// 			mandatory_input = append(mandatory_input,"EntryName")
// 			mandatory_input = append(mandatory_input,"ApprovalPosisi")
// 			mandatory_input = append(mandatory_input,"ApprovalListValidasi")
// 			mandatory_input = append(mandatory_input,"TotalBobot")
// 			mandatory_input = append(mandatory_input,"TotalPencapaian")
// 			mandatory_input = append(mandatory_input,"DataValidasi")
// 			// set mandatory input
			
// 			cek_mandatory := 0
// 			for _, val := range mandatory_input {
// 				if input[val] == "" || input[val] == nil {
// 					cek_mandatory++
// 				}
// 			}
			
// 			if cek_mandatory == 0 {

// 				err := models.InputValidasi(input)

// 				if err == nil {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil {
// 							ErrorCode 		: "ES-000",
// 							ResponseCode 	: "000",
// 							ResponseDesc	: "Success",
// 						},
// 					}
// 				} else {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil{
// 							ErrorCode		: "ER-004",
// 							ResponseCode 	: "004",
// 							ResponseDesc	: err.Error(),
// 						},
// 					}
// 				}
// 			} else {
// 				dataResponse = st.Response {
// 					Response : st.ResponseNil{
// 						ErrorCode		: "ER-001",
// 						ResponseCode 	: "001",
// 						ResponseDesc	: "Invalid Data",
// 					},
// 				}
// 			}
// 		} else {
// 			dataResponse = st.Response {
// 				Response : st.ResponseNil{
// 					ErrorCode		: "ER-001",
// 					ResponseCode 	: "001",
// 					ResponseDesc	: "Invalid Data",
// 				},
// 			}
// 		}
// 	} else {
// 		dataResponse = st.Response {
// 			Response : st.ResponseNil{
// 				ErrorCode		: "ER-001",
// 				ResponseCode 	: "001",
// 				ResponseDesc	: "Invalid Data",
// 			},
// 		}
// 	}

// 	response, _ := json.Marshal(dataResponse)

// 	// create log auditrail
// 	req, _ := json.Marshal(request)
// 	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "InputValidasi", string(req), string(response), "")
// 	// create log auditrail

// 	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
// }

// func ApprovalValidasi(c echo.Context) error {
// 	var dataResponse 	st.DataResponse
// 	var request			map[string]interface{}
// 	var input 			map[string]interface{}

// 	if c.FormValue("REQUEST") != "" {
// 		request				= map[string]interface{}{}
// 		request["REQUEST"]	= c.FormValue("REQUEST")
// 		jsonMap := make(map[string]interface{})
// 		err := json.Unmarshal([]byte(c.FormValue("REQUEST")), &jsonMap)
		
// 		if err == nil {
// 			input	= map[string]interface{}{}
// 			for k, v := range jsonMap {
// 				input[k] = v
// 			}
// 			input["User"] = c.Request().Header.Get("User")

// 			// set mandatory input
// 			var mandatory_input []string
// 			mandatory_input = append(mandatory_input,"IdPengajuan")
// 			mandatory_input = append(mandatory_input,"Status")
// 			mandatory_input = append(mandatory_input,"ApprovalList")
// 			// set mandatory input
			
// 			cek_mandatory := 0
// 			for _, val := range mandatory_input {
// 				if input[val] == "" || input[val] == nil {
// 					cek_mandatory++
// 				}
// 			}
			
// 			if cek_mandatory == 0 {
// 				err := models.ApprovalValidasi(input)

// 				if err == nil {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil {
// 							ErrorCode 		: "ES-000",
// 							ResponseCode 	: "000",
// 							ResponseDesc	: "Success",
// 						},
// 					}
// 				} else {
// 					dataResponse = st.Response {
// 						Response : st.ResponseNil{
// 							ErrorCode		: "ER-004",
// 							ResponseCode 	: "004",
// 							ResponseDesc	: err.Error(),
// 						},
// 					}
// 				}
// 			} else {
// 				dataResponse = st.Response {
// 					Response : st.ResponseNil{
// 						ErrorCode		: "ER-001",
// 						ResponseCode 	: "001",
// 						ResponseDesc	: "Invalid Data*",
// 					},
// 				}
// 			}
// 		} else {
// 			dataResponse = st.Response {
// 				Response : st.ResponseNil{
// 					ErrorCode		: "ER-001",
// 					ResponseCode 	: "001",
// 					ResponseDesc	: "Invalid Data**",
// 				},
// 			}
// 		}
// 	} else {
// 		dataResponse = st.Response {
// 			Response : st.ResponseNil{
// 				ErrorCode		: "ER-001",
// 				ResponseCode 	: "001",
// 				ResponseDesc	: "Invalid Data***",
// 			},
// 		}
// 	}

// 	response, _ := json.Marshal(dataResponse)

// 	// create log auditrail
// 	req, _ := json.Marshal(request)
// 	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "ApprovalValidasi", string(req), string(response), "")
// 	// create log auditrail

// 	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
// }
