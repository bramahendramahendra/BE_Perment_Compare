package service

import (
	"encoding/json"
	"net/http"
	"bytes"
	"crypto/tls"
	// "time"
	"fmt"
	// st "api/briperment/struct"
	models "api/briperment/models"
	// conv "strconv"
    db "api/briperment/config"
)

func GetToken() (string, error){
	type Response 	map[string]interface{}
	var token string

	userid, userpass, userurl, _, err, _ := models.GetUrl("GetToken", "", "")

	msg 					:= map[string]interface{}{}
	msg["client_id"]		= userid
	msg["client_secret"]	= userpass
	msg["grant_type"]		= "client_credentials"
	request, _				:= json.Marshal(msg)
	
	req, err := http.NewRequest("POST", userurl, bytes.NewBuffer(request))

	if err == nil {
		req.Header.Set("Content-Type", "application/json")
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}

		client := &http.Client{Transport: tr}
		resp, err := client.Do(req)

		if err == nil {
			if resp != nil {
				defer resp.Body.Close()
			}
			
			responseBody := make(Response)
			err = json.NewDecoder(resp.Body).Decode(&responseBody)
			if err != nil {
				return token, err
			}
			if responseBody["error"] == nil {
				token 	= responseBody["access_token"].(string)
				db, err := db.Default()
				if err != nil {
					return token, err
				}
				defer db.Close()
				
				qry 	:= "update param_token_edm set token=?, insert_date=NOW()"

				tx, err := db.Begin()
				if err != nil { 
					return token, err
				}

				update_periode, err := tx.Prepare(qry)
				if err != nil {
					return token, err
				} else {
					defer update_periode.Close()

					_, err = update_periode.Exec(token)
					
					if err != nil {
						tx.Rollback()
					} else {
						tx.Commit()
					}
				}
			} else {
				token = ""
			}
		}
	}
	return token, err
}

func GetDataKPI(param map[string]interface{}) (interface{}, error){
	type Response 	map[string]interface{}
	var data interface{}
	var count int
	var token string

	db, err := db.Default()
	if err != nil {
		return token, err
	}
	defer db.Close()

	db.QueryRow("select count(*) from param_token_edm where TIMESTAMPDIFF(HOUR, insert_date, NOW()) >= 11").Scan(&count)

	if count > 0 {	
		token,  err = GetToken()
	} else {
		db.QueryRow("select token from param_token_edm limit 1").Scan(&token)
	}
	


	if token != "" {
		_, _, userurl, _, err, _ := models.GetUrl("GetDataKPI", "", "")

		msg 				:= map[string]interface{}{}
		msg["TAHUN"]		= param["Tahun"].(string)
		msg["KUARTAL"]		= param["Triwulan"].(string)
		msg["ID_KPI"]		= param["Id_kpi"].(string)
		request, _			:= json.Marshal(msg)
		
		
		req, err := http.NewRequest("POST", userurl, bytes.NewBuffer(request))
		fmt.Println(req)
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			tr := &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			}
	
			client := &http.Client{Transport: tr}
			resp, err := client.Do(req)

			if err == nil {
				if resp != nil {
					defer resp.Body.Close()
				}
				
				responseBody := make(Response)
				err = json.NewDecoder(resp.Body).Decode(&responseBody)
				if err != nil {
					return data, err
				}
				if responseBody["success"].(bool) == true {
					resp_data	:= responseBody["data"].([]interface{})
					data		= resp_data[0]
				} else {
					data = nil
				}
			}
		}

	}
	return data, err
}