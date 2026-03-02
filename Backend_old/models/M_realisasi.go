package models

import (
	"fmt"
	// "strings"
	// "time"
	// sha256 "crypto/sha256"
	// hex "encoding/hex"
	str "strconv"
    db "api/briperment/config"
    // st "api/briperment/struct"
	_ "assets/mysql"
)

func InputRealisasi(param map[string]interface{}) error {
	var count int

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select count(1) as count from data_kpi where status in (2,4,80,81) and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

	if count == 1 {
		qry := "update data_kpi set status=?, entry_user_realisasi=?, entry_name_realisasi=?, entry_time_realisasi=NOW(), approval_posisi=?, approval_list_realisasi=?  where id_pengajuan=?"

		qry_detail := "update data_kpi_detail set lampiran_file = ? where id_detail = ?"

		qry_kpi_sub_detail := "update data_kpi_subdetail set realisasi=?, realisasi_kuantitatif=?, realisasi_validated=?, realisasi_kuantitatif_validated=?, realisasi_keterangan=?, pencapaian=?, skor=?, realisasi_qualifier=?, realisasi_kuantitatif_qualifier=? where id_detail=? and id_sub_detail = ?"

		qry_detail_challenge_lamp := "update data_challenge_detail set lampiran_evidence = ? where id_detail_challenge = ?"
		qry_detail_method_lamp := "update data_method_detail set lampiran_evidence = ? where id_detail_method = ?"

		qry_detail_challenge := "update data_challenge_detail set realisasi_challenge = ? where id_detail_challenge = ?"
		qry_detail_method := "update data_method_detail set realisasi_method = ? where id_detail_method = ?"

		tx, err := db.Begin()
		if err != nil {
			return err
		}

		update_kpi, err := tx.Prepare(qry)
		update_kpi_detail, err := tx.Prepare(qry_detail)
		update_kpi_sub_detail, err := tx.Prepare(qry_kpi_sub_detail)

		update_detail_challenge_lamp, err := tx.Prepare(qry_detail_challenge_lamp)
		update_detail_method_lamp, err := tx.Prepare(qry_detail_method_lamp)

		update_detail_challenge, err := tx.Prepare(qry_detail_challenge)
		update_detail_method, err := tx.Prepare(qry_detail_method)

		if err != nil {
			return err
		} else {
			defer update_kpi.Close()
			defer update_kpi_detail.Close()
			defer update_kpi_sub_detail.Close()

			defer update_detail_challenge_lamp.Close()
			defer update_detail_method_lamp.Close()

			defer update_detail_challenge.Close()
			defer update_detail_method.Close()

			_, err = update_kpi.Exec(param["StatusDraft"].(string), param["User"].(string), param["EntryName"].(string), param["ApprovalPosisi"].(string), param["ApprovalListRealisasi"].(string), param["IdPengajuan"].(string))

			DataRealisasi := param["DataRealisasi"].([]interface{})

			limit := len(DataRealisasi)
			for i := 0; i < int(limit); i++ {
				var Pencapaian float64
				var Skor float64
				DataDetail := DataRealisasi[i].(map[string]interface{})

				Capping, _ := str.ParseFloat(DataDetail["Capping"].(string), 64)
				TargetKuantitatif, _ := str.ParseFloat(DataDetail["TargetKuantitatif"].(string), 64)
				RealisasiKuantitatif, _ := str.ParseFloat(DataDetail["RealisasiKuantitatif"].(string), 64)
				Bobot, _ := str.ParseFloat(DataDetail["Bobot"].(string), 64)
				if DataDetail["Rumus"].(string) == "1" {
					Pencapaian = (RealisasiKuantitatif / TargetKuantitatif) * 100
					if Pencapaian > Capping {
						Pencapaian = Capping
					}
					Skor = (Pencapaian * Bobot) / 100

				} else if DataDetail["Rumus"].(string) == "0" {
					Pencapaian = (TargetKuantitatif / RealisasiKuantitatif) * 100
					if Pencapaian > Capping {
						Pencapaian = Capping
					}
					Skor = (Pencapaian * Bobot) / 100
				} else {
					Pencapaian = 0
					Skor = 0
				}

				_, err = update_kpi_sub_detail.Exec(DataDetail["Realisasi"].(string), DataDetail["RealisasiKuantitatif"].(string), DataDetail["Realisasi"].(string), DataDetail["RealisasiKuantitatif"].(string), DataDetail["RealisasiKeterangan"].(string), Pencapaian, Skor, DataDetail["RealisasiQualifier"].(string), DataDetail["RealisasiKuantitatifQualifier"].(string), DataDetail["IdDetail"].(string), DataDetail["IdSubDetail"].(string))
			}

			DataLampiran := param["DataLampiran"].([]interface{})

			limitFile := len(DataLampiran)

			for j := 0; j < int(limitFile); j++ {
				dataLampiranFile := DataLampiran[j].(map[string]interface{})
				lampiranFile := dataLampiranFile["LampiranFile"]
				idPengajuan := dataLampiranFile["IdDetail"]

				_, err = update_kpi_detail.Exec(lampiranFile, idPengajuan)

			}

			DataLampiranChallenge := param["DataLampiranChallenge"].([]interface{})

			limitFileChallenge := len(DataLampiranChallenge)

			for k := 0; k < int(limitFileChallenge); k++ {
				dataLampiranFileChallenge := DataLampiranChallenge[k].(map[string]interface{})
				lampiranFileChallenge := dataLampiranFileChallenge["LampiranEvidence"]
				IdDetailChallenge := dataLampiranFileChallenge["IdDetailChallenge"]

				_, err = update_detail_challenge_lamp.Exec(lampiranFileChallenge, IdDetailChallenge)

			}

			DataRealisasiChallenge := param["DataRealisasiChallenge"].([]interface{})

			limitRealisasiChallenge := len(DataRealisasiChallenge)

			for l := 0; l < int(limitRealisasiChallenge); l++ {
				dataRealisasiChallenge := DataRealisasiChallenge[l].(map[string]interface{})
				realisasiChallenge := dataRealisasiChallenge["realisasiChallenge"]
				IdDetailChallenge := dataRealisasiChallenge["idDetailChallenge"]

				_, err = update_detail_challenge.Exec(realisasiChallenge, IdDetailChallenge)

			}

			DataLampiranMethod := param["DataLampiranMethod"].([]interface{})

			limitFileMethod := len(DataLampiranMethod)

			for m := 0; m < int(limitFileMethod); m++ {
				dataLampiranFileMethod := DataLampiranMethod[m].(map[string]interface{})
				lampiranFileMethod := dataLampiranFileMethod["LampiranEvidence"]
				IdDetailMethod := dataLampiranFileMethod["IdDetailMethod"]

				_, err = update_detail_method_lamp.Exec(lampiranFileMethod, IdDetailMethod)

			}

			DataRealisasiMethod := param["DataRealisasiMethod"].([]interface{})

			limitRealisasiMethod := len(DataRealisasiMethod)

			for n := 0; n < int(limitRealisasiMethod); n++ {
				dataRealisasiMethod := DataRealisasiMethod[n].(map[string]interface{})
				realisasiMethod := dataRealisasiMethod["realisasiMethod"]
				idDetailMethod := dataRealisasiMethod["idDetailMethod"]

				_, err = update_detail_method.Exec(realisasiMethod, idDetailMethod)

			}

			if err != nil {
				tx.Rollback()
			} else {
				var periode string
				var triwulan string
				db.QueryRow("select periode, triwulan from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&periode, &triwulan)

				var err_notif int

				if param["StatusDraft"].(string) == "3" {
					code, _ := InsertNotif(param["IdPengajuan"].(string), "Realisasi "+periode+" "+triwulan, param["User"].(string), param["ApprovalPosisi"].(string), "approval_realisasi")
					if code != "000" {
						err_notif++
					}
				}

				tx.Commit()

			}
		}
	} else {
		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
	}

	return err
}
func ApprovalRealisasi(param map[string]interface{}) error {
	var count int
	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select count(*) as count from data_kpi where status=3 and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

	if count > 0 {
		tx, _ := db.Begin()

		if param["Status"].(string) == "approve" {

			if param["ApprovalPosisi"].(string) == "" {
				update_data, err := tx.Prepare("Update data_kpi set status=5, approval_list_realisasi=? WHERE id_pengajuan=?")
				
				if err != nil {
					return err
				} else {
					defer update_data.Close()
					
					_, err := update_data.Exec(param["ApprovalList"].(string), param["IdPengajuan"].(string))
					if err != nil {
						tx.Rollback()
						return err
					}  else {
						tx.Commit()
						return err
					}
				}
			} else {
				
				update_data, err := tx.Prepare("Update data_kpi set approval_posisi=?, approval_list_realisasi=? WHERE id_pengajuan=?")
				
				if err != nil {
					return err
				} else {
					defer update_data.Close()
					
					_, err_data := update_data.Exec(param["ApprovalPosisi"].(string), param["ApprovalList"].(string), param["IdPengajuan"].(string))
					
					if err_data != nil {
						tx.Rollback()
						return err_data
					}  else {
						code, desc := InsertNotif(param["IdPengajuan"].(string), "Approval Realisasi, ID : "+param["IdPengajuan"].(string), param["User"].(string), param["ApprovalPosisi"].(string), "approval_realisasi")
	
						if code == "000" {
							tx.Commit()
							return err_data
						} else {
							return fmt.Errorf(desc)
						}
					}
				}
			}

		} else if param["Status"].(string) == "reject"  {
			var entryuser	string
			db.QueryRow("select entry_user_realisasi from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&entryuser)

			update_data, err := tx.Prepare("Update data_kpi set status=4, approval_list_realisasi=?,catatan_tolakan = ? WHERE id_pengajuan=?")
			
			if err != nil {
				return err
			} else {
				defer update_data.Close()
				
				_, err_data := update_data.Exec(param["ApprovalList"].(string),param["CatatanTolakan"].(string), param["IdPengajuan"].(string))
				
				if err_data != nil {
					tx.Rollback()
					return err_data
				}  else {
					code, desc := InsertNotif(param["IdPengajuan"].(string),  "Realisasi Ditolak, ID : "+param["IdPengajuan"].(string), param["User"].(string), entryuser, "realisasi_ditolak")

					if code == "000" {
						tx.Commit()
						return err_data
					} else {
						return fmt.Errorf(desc)
					}
				}
			}

		}
	} else {
		return fmt.Errorf("Data Not Found")
	}
	return err	
}
func RealisasiBatal(param map[string]interface{}) error {
	var count 		int

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select count(1) as count from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)
	
	if count == 1 {
		qry 	:= "update data_kpi set status=81 where id_pengajuan=?"
		
		tx, err := db.Begin()
		if err != nil { 
			return err 
		}

		update_kpi, err := tx.Prepare(qry)
		if err != nil {
			return err
		} else {
			defer update_kpi.Close()

			_, err = update_kpi.Exec(param["IdPengajuan"].(string))

			if err != nil {
				tx.Rollback()
			} else {
				var penerima_notif string

				db.QueryRow("select approval_posisi from data_kpi where id_pengajuan = ?",param["IdPengajuan"].(string)).Scan(&penerima_notif)
				db.QueryRow("delete from log_notif where key_notif = ? and status = 0 and user_penerima = ? ",param["IdPengajuan"].(string),penerima_notif)

				tx.Commit()
			}
		}
	} else {
		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
	}

	return err
}
