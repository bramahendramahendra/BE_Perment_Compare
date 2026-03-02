package models

import (
	"fmt"
	"strings"
	"time"
	// sha256 "crypto/sha256"
	// hex "encoding/hex"
	str "strconv"
    db "api/briperment/config"
    // st "api/briperment/struct"
	_ "assets/mysql"
)



// func GetKpiDetailAll(param map[string]interface{}) (st.KpiDetails, int, string, error, error) {
// 	var Datas = st.KpiDetails{}
// 	db, err := db.Default()
// 	if err != nil {
// 		return Datas, 0, "ED-004", fmt.Errorf("Connection Database Failed"), err
// 	}
// 	defer db.Close()

// 	var count int

// 	selected_column := "id_pengajuan, id_detail, id_kpi, kpi, rumus, otomatis, perspektif, capping, bobot , target_triwulan , target_kuantitatif_triwulan, target_tahunan , target_kuantitatif_tahunan, realisasi, realisasi_kuantitatif, IFNULL(realisasi_keterangan, '') realisasi_keterangan, realisasi_validated,realisasi_kuantitatif_validated, IFNULL(validasi_keterangan, '') validasi_keterangan, pencapaian, skor"

// 	sql_count := "SELECT count(1) FROM data_kpi_detail where id_pengajuan=?"
// 	sql_query := "SELECT "+selected_column+" FROM data_kpi_detail where id_pengajuan=? order by id_detail ASC"

// 	//query count data
// 	db.QueryRow(sql_count, param["IdPengajuan"].(string)).Scan(&count)
// 	rows, err := db.Query(sql_query, param["IdPengajuan"].(string))

// 	if err != nil {
// 		return Datas, 0, "ER-099", fmt.Errorf("General Error"), err
// 	}
	
// 	defer rows.Close()
// 	for rows.Next() {
// 		var each st.KpiDetail
// 		var err = rows.Scan(&each.IdPengajuan, &each.IdDetail, &each.Id_kpi, &each.Kpi, &each.Rumus, &each.Otomatis, &each.Perspektif, &each.Capping, &each.Bobot , &each.Target_triwulan , &each.Target_kuantitatif_triwulan, &each.Target_tahunan , &each.Target_kuantitatif_tahunan, &each.Realisasi, &each.Realisasi_kuantitatif, &each.Realisasi_keterangan, &each.Realisasi_validated, &each.Realisasi_kuantitatif_validated, &each.Validasi_keterangan, &each.Pencapaian, &each.Skor)
		
// 		if err != nil {
// 			return Datas, 0, "", err, err
// 		}

// 		Datas = append(Datas, each)
// 	}

// 	//_, _ = UpdateNotif(param)
	
// 	return Datas, count, "", err, err
// }

func BackupUpdateKPI(param map[string]interface{}) error {
	var count 		int

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select count(1) as count from data_kpi where status=2 and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

	if count == 1 {
		qry 	:= "update data_kpi set status=0, entry_user=?, entry_name=?, entry_time=NOW(), approval_posisi=?, approval_list=? where id_pengajuan=?"
		qry_del := "delete from data_kpi_detail where id_pengajuan=?"
		qry_kpi := "insert into data_kpi_detail (id_pengajuan, id_detail, tahun, triwulan, id_kpi, kpi, rumus, otomatis, perspektif, capping, bobot, target_triwulan, target_kuantitatif_triwulan,target_tahunan, target_kuantitatif_tahunan) values %s"
		
		
		valueStrings	:= []string{}
		valueArgs 		:= []interface{}{}

		DataKPIAll := param["DataKPI"].([]interface{})
				
		limit 		:= len(DataKPIAll)
		idPengajuan := param["IdPengajuan"].(string)
		for i := 0; i < int(limit); i++ {
			inc	:= "000"+str.Itoa(i) 
			id	:= idPengajuan+string(inc[len(inc)-3:])

			DataDetail := DataKPIAll[i].(map[string]interface{})
			
			valueStrings = append(valueStrings, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
			valueArgs = append(valueArgs,idPengajuan)
			valueArgs = append(valueArgs,id)
			valueArgs = append(valueArgs,param["Tahun"].(string))
			valueArgs = append(valueArgs,param["Triwulan"].(string))
			valueArgs = append(valueArgs,DataDetail["Id_kpi"].(string))
			valueArgs = append(valueArgs,DataDetail["KPI"].(string))
			valueArgs = append(valueArgs,DataDetail["Rumus"].(string))
			valueArgs = append(valueArgs,DataDetail["Otomatis"].(string))
			valueArgs = append(valueArgs,DataDetail["Perspektif"].(string))
			valueArgs = append(valueArgs,DataDetail["Capping"].(string))
			valueArgs = append(valueArgs,DataDetail["Bobot"].(string))
			valueArgs = append(valueArgs,DataDetail["TargetTriwulan"].(string))
			valueArgs = append(valueArgs,DataDetail["TargetKuantitatifTriwulan"].(string))
			valueArgs = append(valueArgs,DataDetail["TargetTahunan"].(string))
			valueArgs = append(valueArgs,DataDetail["TargetKuantitatifTahunan"].(string))
		}
		qry_kpi = fmt.Sprintf(qry_kpi, strings.Join(valueStrings, ","))

		tx, err := db.Begin()
		if err != nil { 
			return err 
		}

		update_kpi, err := tx.Prepare(qry)
		del_kpi_detail, err := tx.Prepare(qry_del)
		insert_detail, err := tx.Prepare(qry_kpi)
		if err != nil {
			return err
		} else {
			defer update_kpi.Close()
			defer del_kpi_detail.Close()
			defer insert_detail.Close()

			_, err = update_kpi.Exec(param["User"].(string), param["EntryName"].(string), param["ApprovalPosisi"].(string), param["ApprovalList"].(string), param["IdPengajuan"].(string))
			_, err = del_kpi_detail.Exec(param["IdPengajuan"].(string))
			_, err = insert_detail.Exec(valueArgs...)
			if err != nil {
				tx.Rollback()
			} else {
				tx.Commit()
			}
		}
	} else {
		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
	}

	return err
}

func UpdateKPITolakan(param map[string]interface{}) error {
	var orgeh 		string
	var orgeh_tx	string
	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select orgeh, orgeh_tx from user where kostl=? order by HILFM asc", param["Kostl"].(string)).Scan(&orgeh, &orgeh_tx)

	t 				:= time.Now()
	year 			:= str.Itoa(t.Year())
	time_format 	:= fmt.Sprintf("%s%02d%02d%02d%02d%02d", year[2:], t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())

	idPengajuan 	:= param["Kostl"].(string)+param["Tahun"].(string)+param["Triwulan"].(string)+time_format

	qry := "insert into data_kpi (id_pengajuan, tahun, triwulan, kostl, kostl_tx, orgeh, orgeh_tx, entry_user, entry_name, entry_time, approval_posisi, approval_list) values (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), ?, ?)"

	qry_kpi := "insert into data_kpi_detail (id_pengajuan, id_detail, tahun, triwulan, id_kpi, kpi, rumus, otomatis, perspektif, capping, bobot, target_triwulan, target_kuantitatif_triwulan,target_tahunan, target_kuantitatif_tahunan) values %s"

	valueStrings	:= []string{}
	valueArgs 		:= []interface{}{}

	DataKPIAll := param["DataKPI"].([]interface{})
			
	limit := len(DataKPIAll)
	
	for i := 0; i < int(limit); i++ {
		inc	:= "000"+str.Itoa(i) 
		id	:= idPengajuan+string(inc[len(inc)-3:])

		DataDetail := DataKPIAll[i].(map[string]interface{})
		
		valueStrings = append(valueStrings, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
		valueArgs = append(valueArgs,idPengajuan)
		valueArgs = append(valueArgs,id)
		valueArgs = append(valueArgs,param["Tahun"].(string))
		valueArgs = append(valueArgs,param["Triwulan"].(string))
		valueArgs = append(valueArgs,DataDetail["Id_kpi"].(string))
		valueArgs = append(valueArgs,DataDetail["KPI"].(string))
		valueArgs = append(valueArgs,DataDetail["Rumus"].(string))
		valueArgs = append(valueArgs,DataDetail["Otomatis"].(string))
		valueArgs = append(valueArgs,DataDetail["Perspektif"].(string))
		valueArgs = append(valueArgs,DataDetail["Capping"].(string))
		valueArgs = append(valueArgs,DataDetail["Bobot"].(string))
		valueArgs = append(valueArgs,DataDetail["TargetTriwulan"].(string))
		valueArgs = append(valueArgs,DataDetail["TargetKuantitatifTriwulan"].(string))
		valueArgs = append(valueArgs,DataDetail["TargetTahunan"].(string))
		valueArgs = append(valueArgs,DataDetail["TargetKuantitatifTahunan"].(string))
	}
	qry_kpi = fmt.Sprintf(qry_kpi, strings.Join(valueStrings, ","))
	
	tx, err := db.Begin()
	if err != nil { 
		return err 
	}

	insert_kpi, err := tx.Prepare(qry)
	if err != nil {
		return err
	} else {
		defer insert_kpi.Close()
		insert_detail, err := tx.Prepare(qry_kpi)

		if err != nil {
			return err
		} else {
			defer insert_detail.Close()
			_, err = insert_kpi.Exec(idPengajuan, param["Tahun"].(string), param["Triwulan"].(string), param["Kostl"].(string), param["KostlTx"].(string), orgeh, orgeh_tx, param["User"].(string), param["EntryName"].(string), param["ApprovalPosisi"].(string), param["ApprovalList"].(string))

			if err != nil {
				tx.Rollback()
				return err
			} else {
				_, err = insert_detail.Exec(valueArgs...)
		
				if err != nil {
					tx.Rollback()
					return err
				} else {
					code, desc := InsertNotif(idPengajuan, param["KostlTx"].(string), param["User"].(string), param["ApprovalPosisi"].(string), "approval_penyusunan")

					if code == "000" {
						tx.Commit()
						return nil
					} else {
						return fmt.Errorf(desc)
					}
				}
			}
		}
	}
	return nil
}

// func GetRealisasiAll(param map[string]interface{}) (st.Kpis, int, string, error, error) {
// 	var Datas = st.Kpis{}
// 	db, err := db.Default()
// 	if err != nil {
// 		return Datas, 0, "004", fmt.Errorf("Connection Database Failed"), err
// 	}
// 	defer db.Close()

// 	var count int
// 	var periode int 
// 	sql_periode := "select count(1) as periode from mst_realisasi where CURRENT_DATE() BETWEEN tgl_awal and tgl_akhir"
// 	db.QueryRow(sql_periode).Scan(&periode)

// 	if periode == 1 {

// 		selected_column := "id_pengajuan, tahun, triwulan, kostl, kostl_tx, orgeh, orgeh_tx, entry_user, entry_name, entry_time, approval_posisi, approval_list, entry_user_realisasi, entry_name_realisasi, IFNULL(entry_time_realisasi, '') entry_time_realisasi, IFNULL(lampiran_realisasi, '') lampiran_realisasi, IFNULL(approval_list_realisasi, '') approval_list_realisasi, entry_user_validasi, entry_name_validasi, IFNULL(entry_time_validasi, '') entry_time_validasi, IFNULL(approval_list_validasi, '') approval_list_validasi, IFNULL(total_bobot, '') total_bobot, IFNULL(total_pencapaian, '') total_pencapaian, status, b.status_desc as status_desc"

// 		sql_count := "SELECT count(1) FROM data_kpi a inner join mst_status b on a.status=b.id_status"
// 		sql_query := "SELECT "+selected_column+" FROM data_kpi a inner join mst_status b on a.status=b.id_status"

// 		// sql_count = sql_count + param["Where"].(string)
// 		// sql_query = sql_query + param["Where"].(string)

// 		if param["Where"].(string) != "" {
// 			sql_query = sql_query + " where "+ param["Where"].(string)
// 			sql_count = sql_count + " where "+ param["Where"].(string)
// 		}
		
// 		if param["Order"].(string) != "" {
// 			sql_query = sql_query +" order by "+ param["Order"].(string)
// 		} else {
// 			sql_query = sql_query +" order by id_pengajuan"
// 		}

// 		if (param["Limit"].(string) != "" && param["Page"].(string) != "") && (param["Limit"].(string) !="0" && param["Page"].(string) !="0") {
// 			int_page, _ := str.Atoi(param["Page"].(string))
// 			int_limit, _ := str.Atoi(param["Limit"].(string))
// 			start_page := int_limit*(int_page-1)
// 			sql_query = sql_query+" limit "+str.Itoa(start_page)+","+param["Limit"].(string)
// 		} else if param["Limit"].(string) != "" && param["Limit"].(string) !="0" {
// 			sql_query = sql_query+" limit 0,"+param["Limit"].(string)
// 		}
// 		//query count data
// 		db.QueryRow(sql_count).Scan(&count)
// 		rows, err := db.Query(sql_query)

// 		if err != nil {
// 			return Datas, 0, "099", fmt.Errorf("General Error"), err
// 		}
		
// 		defer rows.Close()
// 		for rows.Next() {
// 			var each st.Kpi
// 			var err = rows.Scan(&each.IdPengajuan, &each.Tahun, &each.Triwulan, &each.Kostl, &each.Kostl_tx, &each.Orgeh, &each.Orgeh_tx, &each.Entry_user, &each.Entry_name, &each.Entry_time, &each.Approval_posisi, &each.Approval_list, &each.Entry_user_realisasi, &each.Entry_name_realisasi, &each.Entry_time_realisasi, &each.Lampiran_realisasi, &each.Approval_list_realisasi, &each.Entry_user_validasi, &each.Entry_name_validasi, &each.Entry_time_validasi, &each.Approval_list_validasi, &each.Total_bobot, &each.Total_pencapaian, &each.Status, &each.StatusDesc)
			
// 			if err != nil {
// 				return Datas, 0, "", err, err
// 			}

// 			Datas = append(Datas, each)
// 		}

// 	} else {
// 		return Datas, 0, "003", fmt.Errorf("Diluar periode input realisasi"), err
// 	}

	
	
// 	return Datas, count, "", err, err
// }

// func ApprovalRealisasi(param map[string]interface{}) error {
// 	var count int
// 	db, err := db.Default()
// 	if err != nil {
// 		return err
// 	}
// 	defer db.Close()

// 	db.QueryRow("select count(*) as count from data_kpi where status=3 and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

// 	if count > 0 {
// 		tx, _ := db.Begin()

// 		if param["Status"].(string) == "approve" {

// 			if param["ApprovalPosisi"].(string) == "" {
// 				update_data, err := tx.Prepare("Update data_kpi set status=5, approval_list_realisasi=? WHERE id_pengajuan=?")
				
// 				if err != nil {
// 					return err
// 				} else {
// 					defer update_data.Close()
					
// 					_, err := update_data.Exec(param["ApprovalList"].(string), param["IdPengajuan"].(string))
// 					if err != nil {
// 						tx.Rollback()
// 						return err
// 					}  else {
// 						tx.Commit()
// 						return err
// 					}
// 				}
// 			} else {
				
// 				update_data, err := tx.Prepare("Update data_kpi set approval_posisi=?, approval_list_realisasi=? WHERE id_pengajuan=?")
				
// 				if err != nil {
// 					return err
// 				} else {
// 					defer update_data.Close()
					
// 					_, err_data := update_data.Exec(param["ApprovalPosisi"].(string), param["ApprovalList"].(string), param["IdPengajuan"].(string))
					
// 					if err_data != nil {
// 						tx.Rollback()
// 						return err_data
// 					}  else {
// 						code, desc := InsertNotif(param["IdPengajuan"].(string), "Approval Realisasi, ID : "+param["IdPengajuan"].(string), param["User"].(string), param["ApprovalPosisi"].(string), "approval_realisasi")
	
// 						if code == "000" {
// 							tx.Commit()
// 							return err_data
// 						} else {
// 							return fmt.Errorf(desc)
// 						}
// 					}
// 				}
// 			}

// 		} else if param["Status"].(string) == "reject"  {
// 			var entryuser	string
// 			db.QueryRow("select entry_user_realisasi from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&entryuser)

// 			update_data, err := tx.Prepare("Update data_kpi set status=4, approval_list_realisasi=? WHERE id_pengajuan=?")
			
// 			if err != nil {
// 				return err
// 			} else {
// 				defer update_data.Close()
				
// 				_, err_data := update_data.Exec(param["ApprovalList"].(string), param["IdPengajuan"].(string))
				
// 				if err_data != nil {
// 					tx.Rollback()
// 					return err_data
// 				}  else {
// 					code, desc := InsertNotif(param["IdPengajuan"].(string),  "Realisasi Ditolak, ID : "+param["IdPengajuan"].(string), param["User"].(string), entryuser, "realisasi_ditolak")

// 					if code == "000" {
// 						tx.Commit()
// 						return err_data
// 					} else {
// 						return fmt.Errorf(desc)
// 					}
// 				}
// 			}

// 		}
// 	} else {
// 		return fmt.Errorf("Data Not Found")
// 	}
// 	return err	
// }

// func InputRealisasi(param map[string]interface{}) error {
// 	var count 		int

// 	db, err := db.Default()
// 	if err != nil {
// 		return err
// 	}
// 	defer db.Close()

// 	db.QueryRow("select count(1) as count from data_kpi where status in (2,4) and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

// 	if count == 1 {
// 		qry 	:= "update data_kpi set status=3, entry_user_realisasi=?, entry_name_realisasi=?, entry_time_realisasi=NOW(), approval_posisi=?, approval_list_realisasi=?, lampiran_realisasi=? where id_pengajuan=?"
// 		//qry_del := "delete from data_kpi_detail where id_pengajuan=?"
// 		qry_kpi := "update data_kpi_detail set realisasi=?, realisasi_kuantitatif=?, realisasi_validated=?, realisasi_kuantitatif_validated=?,realisasi_keterangan=?, pencapaian=?, skor=? where id_detail=?"

// 		tx, err := db.Begin()
// 		if err != nil { 
// 			return err 
// 		}

// 		update_kpi, err := tx.Prepare(qry)
// 		update_detail, err := tx.Prepare(qry_kpi)
// 		if err != nil {
// 			return err
// 		} else {
// 			defer update_kpi.Close()
// 			defer update_detail.Close()

// 			_, err = update_kpi.Exec(param["User"].(string), param["EntryName"].(string), param["ApprovalPosisi"].(string), param["ApprovalListRealisasi"].(string), param["LampiranRealisasi"].(string), param["IdPengajuan"].(string))
			
// 			DataRealisasi := param["DataRealisasi"].([]interface{})
				
// 			limit 		:= len(DataRealisasi)
// 			for i := 0; i < int(limit); i++ {
// 				var Pencapaian	float64
// 				var Skor 		float64
// 				DataDetail := DataRealisasi[i].(map[string]interface{})
				
// 				Capping, _ 				:= str.ParseFloat(DataDetail["Capping"].(string), 64);
// 				TargetKuantitatif, _ 	:= str.ParseFloat(DataDetail["TargetKuantitatif"].(string), 64);
// 				RealisasiKuantitatif, _ := str.ParseFloat(DataDetail["RealisasiKuantitatif"].(string), 64);
// 				Bobot, _ 				:= str.ParseFloat(DataDetail["Bobot"].(string), 64);
// 				if DataDetail["Rumus"].(string) == "1"  {
// 					Pencapaian 	= (RealisasiKuantitatif/TargetKuantitatif) * 100
// 					if Pencapaian > Capping {
// 						Pencapaian = Capping
// 					}
// 					Skor		= (Pencapaian*Bobot) / 100
					
// 				} else if DataDetail["Rumus"].(string) == "0" {
// 					Pencapaian 	= (TargetKuantitatif/RealisasiKuantitatif) * 100
// 					if Pencapaian > Capping {
// 						Pencapaian = Capping
// 					}
// 					Skor		= (Pencapaian*Bobot) / 100
// 				} else {
// 					Pencapaian 	= 0
// 					Skor		= 0
// 				}

// 				_, err = update_detail.Exec(DataDetail["Realisasi"].(string), DataDetail["RealisasiKuantitatif"].(string), DataDetail["Realisasi"].(string), DataDetail["RealisasiKuantitatif"].(string), DataDetail["RealisasiKeterangan"].(string), Pencapaian, Skor, DataDetail["IdDetail"].(string))
// 			}
// 			if err != nil {
// 				tx.Rollback()
// 			} else {
// 				var periode		string
// 				var triwulan	string
// 				db.QueryRow("select periode, triwulan from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&periode, &triwulan)

// 				code, desc := InsertNotif(param["IdPengajuan"].(string), "Realisasi "+periode+" "+triwulan, param["User"].(string), param["ApprovalPosisi"].(string), "approval_realisasi")

// 				if code == "000" {
// 					tx.Commit()
// 				} else {
// 					return fmt.Errorf(desc)
// 				}
// 			}
// 		}
// 	} else {
// 		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
// 	}

// 	return err
// }

// func InputValidasi(param map[string]interface{}) error {
// 	var count 		int

// 	db, err := db.Default()
// 	if err != nil {
// 		return err
// 	}
// 	defer db.Close()

// 	db.QueryRow("select count(1) as count from data_kpi where status in (5,7) and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

// 	if count == 1 {
// 		qry 	:= "update data_kpi set status=6, entry_user_validasi=?, entry_name_validasi=?, entry_time_validasi=NOW(), approval_posisi=?, approval_list_validasi=?, total_bobot=?, total_pencapaian=? where id_pengajuan=?"
// 		//qry_del := "delete from data_kpi_detail where id_pengajuan=?"
// 		qry_kpi := "update data_kpi_detail set realisasi_validated=?, realisasi_kuantitatif_validated=?, pencapaian=?, skor=?, validasi_keterangan=? where id_detail=?"

// 		tx, err := db.Begin()
// 		if err != nil { 
// 			return err 
// 		}

// 		update_kpi, err := tx.Prepare(qry)
// 		update_detail, err := tx.Prepare(qry_kpi)
// 		if err != nil {
// 			return err
// 		} else {
// 			defer update_kpi.Close()
// 			defer update_detail.Close()

// 			_, err = update_kpi.Exec(param["User"].(string), param["EntryName"].(string), param["ApprovalPosisi"].(string), param["ApprovalListValidasi"].(string), param["TotalBobot"].(string), param["TotalPencapaian"].(string), param["IdPengajuan"].(string))
			
// 			DataValidasi := param["DataValidasi"].([]interface{})
				
// 			limit 		:= len(DataValidasi)
// 			for i := 0; i < int(limit); i++ {
// 				DataDetail := DataValidasi[i].(map[string]interface{})

// 				_, err = update_detail.Exec(DataDetail["RealisasiValidated"].(string), DataDetail["RealisasiKuantitatifValidated"].(string), DataDetail["Pencapaian"].(string), DataDetail["Skor"].(string), DataDetail["ValidasiKeterangan"].(string), DataDetail["IdDetail"].(string))
// 			}
// 			if err != nil {
// 				tx.Rollback()
// 			} else {
// 				var kostl_tx	string
// 				db.QueryRow("select kostl_tx from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&kostl_tx)

// 				code, desc := InsertNotif(param["IdPengajuan"].(string), "Validasi "+kostl_tx, param["User"].(string), param["ApprovalPosisi"].(string), "approval_validasi")

// 				if code == "000" {
// 					tx.Commit()
// 				} else {
// 					return fmt.Errorf(desc)
// 				}
// 			}
// 		}
// 	} else {
// 		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
// 	}

// 	return err
// }

// func ApprovalValidasi(param map[string]interface{}) error {
// 	var count int
// 	db, err := db.Default()
// 	if err != nil {
// 		return err
// 	}
// 	defer db.Close()

// 	db.QueryRow("select count(*) as count from data_kpi where status=6 and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

// 	if count > 0 {
// 		tx, _ := db.Begin()

// 		if param["Status"].(string) == "approve" {

// 			if param["ApprovalPosisi"].(string) == "" {
// 				update_data, err := tx.Prepare("Update data_kpi set status=8, approval_list_validasi=? WHERE id_pengajuan=?")
				
// 				if err != nil {
// 					return err
// 				} else {
// 					defer update_data.Close()
					
// 					_, err := update_data.Exec(param["ApprovalList"].(string), param["IdPengajuan"].(string))
// 					if err != nil {
// 						tx.Rollback()
// 						return err
// 					}  else {
// 						tx.Commit()
// 						return err
// 					}
// 				}
// 			} else {
				
// 				update_data, err := tx.Prepare("Update data_kpi set approval_posisi=?, approval_list_validasi=? WHERE id_pengajuan=?")
				
// 				if err != nil {
// 					return err
// 				} else {
// 					defer update_data.Close()
					
// 					_, err_data := update_data.Exec(param["ApprovalPosisi"].(string), param["ApprovalList"].(string), param["IdPengajuan"].(string))
					
// 					if err_data != nil {
// 						tx.Rollback()
// 						return err_data
// 					}  else {
// 						code, desc := InsertNotif(param["IdPengajuan"].(string), "Approval Validasi, ID : "+param["IdPengajuan"].(string), param["User"].(string), param["ApprovalPosisi"].(string), "approval_validasi")
	
// 						if code == "000" {
// 							tx.Commit()
// 							return err_data
// 						} else {
// 							return fmt.Errorf(desc)
// 						}
// 					}
// 				}
// 			}

// 		} else if param["Status"].(string) == "reject"  {

// 			update_data, err := tx.Prepare("Update data_kpi set status=7, approval_list_validasi=? WHERE id_pengajuan=?")
			
// 			if err != nil {
// 				return err
// 			} else {
// 				defer update_data.Close()

// 				var entryuser	string
// 				db.QueryRow("select entry_user_validasi from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&entryuser)
				
// 				_, err_data := update_data.Exec(param["ApprovalList"].(string), param["IdPengajuan"].(string))
				
// 				if err_data != nil {
// 					tx.Rollback()
// 					return err_data
// 				}  else {
// 					code, desc := InsertNotif(param["IdPengajuan"].(string),  "Validasi Ditolak, ID : "+param["IdPengajuan"].(string), param["User"].(string), entryuser, "validasi_ditolak")

// 					if code == "000" {
// 						tx.Commit()
// 						return err_data
// 					} else {
// 						return fmt.Errorf(desc)
// 					}
// 				}
// 			}

// 		}
// 	} else {
// 		return fmt.Errorf("Data Not Found")
// 	}
// 	return err	
// }

// func RealisasiBatal(param map[string]interface{}) error {
// 	var count 		int

// 	db, err := db.Default()
// 	if err != nil {
// 		return err
// 	}
// 	defer db.Close()

// 	db.QueryRow("select count(1) as count from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

// 	if count == 1 {
// 		qry 	:= "update data_kpi set status=99, entry_user_realisasi='', entry_name_realisasi='', entry_time_realisasi=NOW(), approval_posisi='', approval_list_realisasi='', lampiran_realisasi='' where id_pengajuan=?"
// 		//qry_del := "delete from data_kpi_detail where id_pengajuan=?"
// 		qry_kpi := "update data_kpi_detail set realisasi='', realisasi_kuantitatif='', realisasi_validated='', realisasi_kuantitatif_validated='',realisasi_keterangan='', pencapaian='', skor='' where id_pengajuan=?"

// 		tx, err := db.Begin()
// 		if err != nil { 
// 			return err 
// 		}

// 		update_kpi, err := tx.Prepare(qry)
// 		update_detail, err := tx.Prepare(qry_kpi)
// 		if err != nil {
// 			return err
// 		} else {
// 			defer update_kpi.Close()
// 			defer update_detail.Close()

// 			_, err = update_kpi.Exec(param["IdPengajuan"].(string))

// 			_, err = update_detail.Exec(param["IdPengajuan"].(string))

// 			if err != nil {
// 				tx.Rollback()
// 			} else {
// 				tx.Commit()
// 			}
// 		}
// 	} else {
// 		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
// 	}

// 	return err
// }

