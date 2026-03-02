package controllers

import (
	// "fmt"
	// "strings"
	"encoding/json"
    "net/http"
    models "api/briperment/models"
    // srv "api/briperment/service"
    st "api/briperment/struct"
	"github.com/labstack/echo"
)

func InsertKPI(c echo.Context) error {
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

			mandatory_input = append(mandatory_input,"IDPengajuan")
			mandatory_input = append(mandatory_input,"Divisi")
			mandatory_input = append(mandatory_input,"Tahun")
			mandatory_input = append(mandatory_input,"Triwulan")
			mandatory_input = append(mandatory_input,"Kostl")
			mandatory_input = append(mandatory_input,"KostlTx")
			mandatory_input = append(mandatory_input,"EntryUser")
			mandatory_input = append(mandatory_input,"EntryName")
			mandatory_input = append(mandatory_input,"EntryTime")
			mandatory_input = append(mandatory_input,"ApprovalPosisi")
			mandatory_input = append(mandatory_input,"ApprovalList")
			mandatory_input = append(mandatory_input,"Kpi")
			mandatory_input = append(mandatory_input, "ChallengeList")
			mandatory_input = append(mandatory_input, "MethodList")
			mandatory_input = append(mandatory_input,"SaveAsDraft")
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
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "InsertKPI", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}
func GetKPIAll(c echo.Context) error {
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
			mandatory_input = append(mandatory_input,"Limit")
			mandatory_input = append(mandatory_input,"User")
			// set mandatory input
			
			cek_mandatory := 0
			for _, val := range mandatory_input {
				if input[val] == "" {
					cek_mandatory++
				}
			}

			if cek_mandatory == 0 {		
				
				Datas, count, errorCode, err, errs := models.GetKPIAll(input)
				if err != nil {
					dataResponse = st.Response {
						Response : st.ResponseNil{
							ErrorCode		: "ER-001",
							ResponseCode 	: errorCode,
							ResponseDesc	: err.Error()+ " - "+errs.Error(),
						},
					}
				} else {
					dataResponse = st.Response {
						Response : st.DataAll {
							ErrorCode 		: "ES-000",
							ResponseCode 	: "000",
							ResponseDesc	: "Success",
							ResponseCount	: count,
							ResponseData	: Datas,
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
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "GetKPIAll", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}
func PenyusunanBatal(c echo.Context) error {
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
			// set mandatory input
			
			cek_mandatory := 0
			for _, val := range mandatory_input {
				if input[val] == "" || input[val] == nil {
					cek_mandatory++
				}
			}
			
			if cek_mandatory == 0 {

				err := models.PenyusunanBatal(input)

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
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "PenyusunanBatal", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}
func ApprovalPenyusunan(c echo.Context) error {
	var dataResponse 	st.DataResponse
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

			// set mandatory input
			var mandatory_input []string
			mandatory_input = append(mandatory_input,"IdPengajuan")
			mandatory_input = append(mandatory_input,"Status")
			mandatory_input = append(mandatory_input,"ApprovalList")
			// set mandatory input
			
			cek_mandatory := 0
			for _, val := range mandatory_input {
				if input[val] == "" || input[val] == nil {
					cek_mandatory++
				}
			}
			
			if cek_mandatory == 0 {
				err := models.ApprovalPenyusunan(input)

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
						ResponseDesc	: "Invalid Data*",
					},
				}
			}
		} else {
			dataResponse = st.Response {
				Response : st.ResponseNil{
					ErrorCode		: "ER-001",
					ResponseCode 	: "001",
					ResponseDesc	: "Invalid Data**",
				},
			}
		}
	} else {
		dataResponse = st.Response {
			Response : st.ResponseNil{
				ErrorCode		: "ER-001",
				ResponseCode 	: "001",
				ResponseDesc	: "Invalid Data***",
			},
		}
	}

	response, _ := json.Marshal(dataResponse)

	// create log auditrail
	req, _ := json.Marshal(request)
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "ApprovalPenyusunan", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}
func UpdateKPI(c echo.Context) error {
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

			mandatory_input = append(mandatory_input,"IDPengajuan")
			mandatory_input = append(mandatory_input,"Divisi")
			mandatory_input = append(mandatory_input,"Tahun")
			mandatory_input = append(mandatory_input,"Triwulan")
			mandatory_input = append(mandatory_input,"Kostl")
			mandatory_input = append(mandatory_input,"KostlTx")
			mandatory_input = append(mandatory_input,"EntryUser")
			mandatory_input = append(mandatory_input,"EntryName")
			mandatory_input = append(mandatory_input,"EntryTime")
			mandatory_input = append(mandatory_input,"ApprovalPosisi")
			mandatory_input = append(mandatory_input,"ApprovalList")
			mandatory_input = append(mandatory_input,"Kpi")
			mandatory_input = append(mandatory_input,"IdPengajuanOld")
			mandatory_input = append(mandatory_input,"StatusOld")
			mandatory_input = append(mandatory_input,"SaveAsDraft")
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
	AuditTrail(c.RealIP(), c.Request().Header.Get("User"), "UpdateKPI", string(req), string(response), "")
	// create log auditrail

	return c.JSONPretty(http.StatusOK, dataResponse, "  ")
}