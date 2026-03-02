package models

import (
	"fmt"
	// "strings"
	// "time"
	// sha256 "crypto/sha256"
	// hex "encoding/hex"
	// str "strconv"
    db "api/briperment/config"
    // st "api/briperment/struct"
	_ "assets/mysql"
)

func InputValidasi(param map[string]interface{}) error {
	var count 		int

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select count(1) as count from data_kpi where status in (5,7,90,91) and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

	if count == 1 {
		qry 	:= "update data_kpi set status=?, entry_user_validasi=?, entry_name_validasi=?, entry_time_validasi=NOW(), approval_posisi=?, approval_list_validasi=?, total_bobot=?, total_pencapaian=?,lampiran_validasi = ?, total_bobot_pengurang=?, total_pencapaian_post=?, qualifier_overall_validasi=? where id_pengajuan=?"
		//qry_del := "delete from data_kpi_detail where id_pengajuan=?"
		qry_kpi := "update data_kpi_subdetail set target_triwulan=?, target_kuantitatif_triwulan=?, realisasi_validated=?, realisasi_kuantitatif_validated=?, pencapaian=?, skor=?, validasi_keterangan=?, pencapaian_qualifier_validated=?, pencapaian_post_qualifier_validated=?, target_qualifier=? where id_pengajuan = ? and id_detail = ? and id_sub_detail = ?"

		tx, err := db.Begin()
		if err != nil { 
			return err 
		}

		update_kpi, err := tx.Prepare(qry)
		update_detail, err := tx.Prepare(qry_kpi)
		if err != nil {
			return err
		} else {
			defer update_kpi.Close()
			defer update_detail.Close()

			_, err = update_kpi.Exec(param["StatusDraft"].(string),param["User"].(string), param["EntryName"].(string), param["ApprovalPosisi"].(string), param["ApprovalListValidasi"].(string), param["TotalBobot"].(string), param["TotalPencapaian"].(string),param["LampiranValidasi"].(string), param["TotalBobotPengurang"], param["TotalPencapaianPost"], param["DataValidasiQualifierOverall"], param["IdPengajuan"].(string))
			
			DataValidasi := param["DataValidasi"].([]interface{})
				
			limit 		:= len(DataValidasi)
			for i := 0; i < int(limit); i++ {
				DataDetail := DataValidasi[i].(map[string]interface{})

				_, err = update_detail.Exec(DataDetail["TargetTriwulanValidated"].(string), DataDetail["TargetKuantitatifValidated"].(string), DataDetail["RealisasiValidated"].(string), DataDetail["RealisasiKuantitatifValidated"].(string), DataDetail["Pencapaian"].(string), DataDetail["Skor"].(string), DataDetail["ValidasiKeterangan"].(string), DataDetail["PencapaianQualifierValidated"], DataDetail["PencapaianPostQualifierValidated"], DataDetail["TargetQualifierValidated"], DataDetail["KeyPengajuan"].(string), DataDetail["KeyDetail"].(string), DataDetail["KeySubDetail"].(string))
			}
			if err != nil {
				tx.Rollback()
			} else {
				var kostl_tx	string
				db.QueryRow("select kostl_tx from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&kostl_tx)

				code, desc := InsertNotif(param["IdPengajuan"].(string), "Validasi "+kostl_tx, param["User"].(string), param["ApprovalPosisi"].(string), "approval_validasi")

				if code == "000" {
					tx.Commit()
				} else {
					return fmt.Errorf(desc)
				}
			}
		}
	} else {
		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
	}

	return err
}
func ApprovalValidasi(param map[string]interface{}) error {
	var count int
	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select count(*) as count from data_kpi where status=6 and id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

	if count > 0 {
		tx, _ := db.Begin()

		if param["Status"].(string) == "approve" {

			if param["ApprovalPosisi"].(string) == "" {
				update_data, err := tx.Prepare("Update data_kpi set status=8, approval_list_validasi=? WHERE id_pengajuan=?")
				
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
				
				update_data, err := tx.Prepare("Update data_kpi set approval_posisi=?, approval_list_validasi=? WHERE id_pengajuan=?")
				
				if err != nil {
					return err
				} else {
					defer update_data.Close()
					
					_, err_data := update_data.Exec(param["ApprovalPosisi"].(string), param["ApprovalList"].(string), param["IdPengajuan"].(string))
					
					if err_data != nil {
						tx.Rollback()
						return err_data
					}  else {
						code, desc := InsertNotif(param["IdPengajuan"].(string), "Approval Validasi, ID : "+param["IdPengajuan"].(string), param["User"].(string), param["ApprovalPosisi"].(string), "approval_validasi")
	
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

			update_data, err := tx.Prepare("Update data_kpi set status=7, approval_list_validasi=?, catatan_tolakan = ? WHERE id_pengajuan=?")
			
			if err != nil {
				return err
			} else {
				defer update_data.Close()

				var entryuser	string
				db.QueryRow("select entry_user_validasi from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&entryuser)
				
				_, err_data := update_data.Exec(param["ApprovalList"].(string),param["CatatanTolakan"].(string), param["IdPengajuan"].(string))
				
				if err_data != nil {
					tx.Rollback()
					return err_data
				}  else {
					code, desc := InsertNotif(param["IdPengajuan"].(string),  "Validasi Ditolak, ID : "+param["IdPengajuan"].(string), param["User"].(string), entryuser, "validasi_ditolak")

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
func ValidasiBatal(param map[string]interface{}) error {
	var count 		int

	db, err := db.Default()
	if err != nil {
		return err
	}
	defer db.Close()

	db.QueryRow("select count(1) as count from data_kpi where id_pengajuan=?", param["IdPengajuan"].(string)).Scan(&count)

	if count == 1 {
		//qry 	:= "update data_kpi set status=91, entry_time_validasi=NOW(), approval_posisi='', approval_list_validasi='', total_bobot='', total_pencapaian='' where id_pengajuan=?"
		//qry_del := "delete from data_kpi_detail where id_pengajuan=?"
		qry := "update data_kpi set status=91, entry_time_validasi=NOW() where id_pengajuan=?"
		//qry_kpi := "update data_kpi_subdetail set realisasi_validated='', realisasi_kuantitatif_validated='', pencapaian='', skor='', validasi_keterangan='' where id_pengajuan=?"

		tx, err := db.Begin()
		if err != nil { 
			return err 
		}

		update_kpi, err := tx.Prepare(qry)
		//update_detail, err := tx.Prepare(qry_kpi)
		if err != nil {
			return err
		} else {
			defer update_kpi.Close()
			//defer update_detail.Close()

			_, err = update_kpi.Exec(param["IdPengajuan"].(string))

			//_, err = update_detail.Exec(param["IdPengajuan"].(string))
			
			if err != nil {
				tx.Rollback()
			} else {
				tx.Commit()
				var penerima_notif string

				db.QueryRow("select approval_posisi from data_kpi where id_pengajuan = ?",param["IdPengajuan"].(string)).Scan(&penerima_notif)
				db.QueryRow("delete from log_notif where key_notif = ? and status = 0 and user_penerima = ? ",param["IdPengajuan"].(string),penerima_notif)

			}
		}
	} else {
		fmt.Errorf("Data not found (ID : ", param["IdPengajuan"].(string), " )")
	}

	return err
}