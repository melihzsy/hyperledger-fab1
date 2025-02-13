package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/hyperledger/fabric-chaincode-go/pkg/cid"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// Araç Doğum Sertifikası Veri Yapısı
type VehicleCertificate struct {
	VehicleID  string `json:"vehicle_id"`
	Owner      string `json:"owner"`
	PersonalID int    `json:"personal_id"`
	Brand      string `json:"brand"`
	Model      string `json:"model"`
	Year       int    `json:"year"`
	Sunroof    bool   `json:"sunroof"`
	FuelType   string `json:"fuel_type"`
}

// Sigorta Poliçesi Veri Yapısı
type InsurancePolicy struct {
	VehicleID        string `json:"vehicle_id"`
	Owner            string `json:"owner"`
	PersonalID       int    `json:"personal_id"`
	Brand            string `json:"brand"`
	Model            string `json:"model"`
	Year             int    `json:"year"`
	InsuranceType    string `json:"insurance_type"` // Kasko, Trafik vb.
	InsuranceStart   string `json:"insurance_start"`
	InsuranceEnd     string `json:"insurance_end"`
	Coverage         string `json:"coverage"`
	InsuranceCompany string `json:"insurance_company"`
	PolicyHolderName string `json:"policy_holder_name"`
}

// SmartContract yapısı
type SmartContract struct {
	contractapi.Contract
}

// Araç doğum sertifikası ekleme (Sadece Trafik organizasyonu tarafından yapılabilir)
func (s *SmartContract) AddVehicleCertificate(ctx contractapi.TransactionContextInterface, vehicleID, owner, brand, model, fuelType string, year, personal_id int, sunroof bool) error {
	mspID, _ := cid.GetMSPID(ctx.GetStub())
	if mspID != "TrafikMSP" {
		return fmt.Errorf("sadece Trafik organizasyonu araç sertifikası ekleyebilir")
	}

	vehicle := VehicleCertificate{
		VehicleID:  vehicleID,
		Owner:      owner,
		PersonalID: personal_id,
		Brand:      brand,
		Model:      model,
		Year:       year,
		Sunroof:    sunroof,
		FuelType:   fuelType,
	}

	vehicleJSON, _ := json.Marshal(vehicle)
	return ctx.GetStub().PutPrivateData("VehicleCertificateCollection", vehicleID, vehicleJSON)
}

func (s *SmartContract) AddInsurancePolicy(ctx contractapi.TransactionContextInterface, vehicleID, owner, brand, model, insuranceType, insuranceStart, insuranceEnd, coverage, policyHolderName string, personal_id, year int) error {
	mspID, _ := cid.GetMSPID(ctx.GetStub())
	if mspID != "SigortaMSP" {
		return fmt.Errorf("sadece sigorta firmaları sigorta poliçesi ekleyebilir")
	}

	insuranceCompany, found, err := cid.GetAttributeValue(ctx.GetStub(), "insurance_company")
	if err != nil {
		return fmt.Errorf("failed to get insurance company attribute: %v", err)
	}

	if !found {
		return fmt.Errorf("insurance company attribute not found in certificate")
	}

	policy := InsurancePolicy{
		VehicleID:        vehicleID,
		Owner:            owner,
		PersonalID:       personal_id,
		Brand:            brand,
		Model:            model,
		Year:             year,
		InsuranceType:    insuranceType,
		InsuranceStart:   insuranceStart,
		InsuranceEnd:     insuranceEnd,
		Coverage:         coverage,
		InsuranceCompany: insuranceCompany,
		PolicyHolderName: policyHolderName,
	}

	policyJSON, err := json.Marshal(policy)
	if err != nil {
		return fmt.Errorf("error marshalling insurance policy: %v", err)
	}

	err = ctx.GetStub().PutPrivateData("InsurancePolicyCollection", vehicleID, policyJSON)
	if err != nil {
		return fmt.Errorf("failed to put insurance policy in private data: %v", err)
	}

	return nil
}

func (s *SmartContract) GetVehicleCertificate(ctx contractapi.TransactionContextInterface, vehicleID string) (*VehicleCertificate, error) {
	// Retrieve the invoking user's MSP ID
	mspID, err := cid.GetMSPID(ctx.GetStub())
	if err != nil {
		return nil, fmt.Errorf("failed to get MSP ID: %v", err)
	}

	// Government peers have full access without identity checks
	if mspID == "GovernmentMSP" {
		vehicleBytes, err := ctx.GetStub().GetPrivateData("VehicleCertificateCollection", vehicleID)
		if err != nil || vehicleBytes == nil {
			return nil, fmt.Errorf("vehicle certificate not found")
		}

		var vehicle VehicleCertificate
		err = json.Unmarshal(vehicleBytes, &vehicle)
		if err != nil {
			return nil, fmt.Errorf("error unmarshaling vehicle data: %v", err)
		}

		return &vehicle, nil
	}

	// For other users, retrieve the personal ID from the client's certificate attributes
	personalIDStr, found, err := cid.GetAttributeValue(ctx.GetStub(), "personalID")
	if err != nil {
		return nil, fmt.Errorf("failed to get personal ID attribute: %v", err)
	}

	if !found {
		return nil, fmt.Errorf("personal ID attribute not found in certificate")
	}

	// Convert the retrieved string to an integer
	personalID, err := strconv.Atoi(personalIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid personal ID format")
	}

	// Fetch vehicle certificate from private data collection
	vehicleBytes, err := ctx.GetStub().GetPrivateData("VehicleCertificateCollection", vehicleID)
	if err != nil || vehicleBytes == nil {
		return nil, fmt.Errorf("vehicle certificate not found")
	}

	var vehicle VehicleCertificate
	err = json.Unmarshal(vehicleBytes, &vehicle)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling vehicle data: %v", err)
	}

	// Check if the owner's identification number matches the user's personal ID
	if vehicle.PersonalID != personalID {
		return nil, fmt.Errorf("access denied: you are not the owner of this vehicle")
	}

	return &vehicle, nil
}

func (s *SmartContract) GetInsurancePolicy(ctx contractapi.TransactionContextInterface, vehicleID string) (*InsurancePolicy, error) {
	mspID, err := cid.GetMSPID(ctx.GetStub())
	if err != nil {
		return nil, fmt.Errorf("failed to get MSP ID: %v", err)
	}

	// Retrieve the insurance policy from the ledger
	policyBytes, err := ctx.GetStub().GetPrivateData("InsurancePolicyCollection", vehicleID)
	if err != nil || policyBytes == nil {
		return nil, fmt.Errorf("insurance policy not found")
	}

	var policy InsurancePolicy
	err = json.Unmarshal(policyBytes, &policy)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling insurance policy: %v", err)
	}

	// Grant full access to government peer
	if mspID == "GovernmentMSP" {
		return &policy, nil
	}

	// Get the insurance company name from the user's certificate attributes
	insuranceCompany, found, err := cid.GetAttributeValue(ctx.GetStub(), "insuranceCompany")
	if err != nil {
		return nil, fmt.Errorf("failed to get insurance company attribute: %v", err)
	}
	if !found {
		return nil, fmt.Errorf("insurance company attribute not found")
	}

	// Allow full access if the insurance company matches the policy's insurer
	if mspID == "SigortaMSP" && policy.InsuranceCompany == insuranceCompany {
		return &policy, nil
	} else if mspID == "SigortaMSP" {
		// Limited access for other insurance companies (only start and end date)
		return &InsurancePolicy{
			VehicleID:      policy.VehicleID,
			InsuranceStart: policy.InsuranceStart,
			InsuranceEnd:   policy.InsuranceEnd,
		}, nil
	}

	return nil, fmt.Errorf("access denied")
}

func main() {
	chaincode, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		fmt.Printf("Chaincode başlatma hatası: %s", err.Error())
	}
	if err := chaincode.Start(); err != nil {
		fmt.Printf("Chaincode başlatılamadı: %s", err.Error())
	}
}
