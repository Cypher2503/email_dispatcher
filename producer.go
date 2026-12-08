package main

import (
	"encoding/csv"
	"os"
)

func loadRecipients(filepath string , ch chan Recipient) error {
	defer close(ch)
	f, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer f.Close()

	r := csv.NewReader(f)

	records, err := r.ReadAll()
	if err != nil {
		return err
	}
	

	for _, record := range records[1:] {
		
		ch <- Recipient{
			Name:         record[0],
			Emailaddress: record[1],
			Companyname:  record[2],
		}
	}

	//sent consumer to process the records

	return nil

}