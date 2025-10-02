package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/hyperledger/fabric-chaincode-go/shim"
	sc "github.com/hyperledger/fabric-protos-go/peer"
	"github.com/hyperledger/fabric/common/flogging"

	"github.com/hyperledger/fabric-chaincode-go/pkg/cid"
)

// Roles
// Role (1) : Individual car owners.
// Role (2) : Insurance companies.
// Role (3) : Authority who can access all the data.

// SmartContract Define the Smart Contract structure
type SmartContract struct {
}

// Car :  Define the car structure, with 4 properties.  Structure tags are used by encoding/json library
type Car struct {
	Make               string `json:"make"`
	Model              string `json:"model"`
	Color              string `json:"color"`
	OwnerID            string `json:"owner"`
	ProductionYear     int    `json:"production_year"`
	VehicleId          string `json:"vehicle_id"`
	DoorNumber         int    `json:"door_number"`
	BodyType           string `json:"body_type"`
	FuelType           string `json:"fuel_type"`
	EngineCapacity     int    `json:"engine_capacity"`
	Torque             int    `json:"torque"`
	Transmission       string `json:"transmission"`
	LicensePlate       string `json:"license_plate"`
	RegistrationDate   string `json:"registration_date"`
	PolicyNumber       string `json:"policy_number"`
	Provider           string `json:"provider"`
	CoverageType       string `json:"coverage_type"`
	StartDate          string `json:"start_date"`
	EndDate            string `json:"end_date"`
	LastInspectDate    string `json:"last_inspection_date"`
	NextInspectDate    string `json:"next_inspection_date"`
	InspectStatus      string `json:"inspection_status"`
	GPS                bool   `json:"gps"`
	Sunroof            bool   `json:"sunroof"`
	LastServiceDate    string `json:"last_service_date"`
	ServiceCenter      string `json:"service_center"`
	UpcomingServiceDue string `json:"upcoming_service_due"`
	ServiceNotes       string `json:"service_notes"`
}

type carPrivateDetails struct {
	Owner         string `json:"owner"`
	Price         string `json:"price"`
	Address       string `json:"address"`
	ContactNumber string `json:"contact_number"`
	Email         string `json:"email"`
}

func atoi(input string) int {
	converted, err := strconv.Atoi(input)
	if err != nil {
		log.Fatalf("Error converting '%s' to integer: %v", input, err)
	}
	return converted
}

// Init ;  Method for initializing smart contract
func (s *SmartContract) Init(APIstub shim.ChaincodeStubInterface) sc.Response {
	return shim.Success(nil)
}

var logger = flogging.MustGetLogger("fabcar_cc")

// Invoke :  Method for INVOKING smart contract
func (s *SmartContract) Invoke(APIstub shim.ChaincodeStubInterface) sc.Response {

	function, args := APIstub.GetFunctionAndParameters()
	logger.Infof("Function name is:  %d", function)
	logger.Infof("Args length is : %d", len(args))

	switch function {
	case "queryCar":
		return s.queryCar(APIstub, args)
	case "initLedger":
		return s.initLedger(APIstub)
	case "createCar":
		return s.createCar(APIstub, args)
	case "queryAllCars":
		return s.queryAllCars(APIstub)
	case "changeCarOwner":
		return s.changeCarOwner(APIstub, args)
	case "getHistoryForAsset":
		return s.getHistoryForAsset(APIstub, args)
	case "queryCarsByOwner":
		return s.queryCarsByOwner(APIstub, args)
	case "restictedMethod":
		return s.restictedMethod(APIstub, args)
	case "test":
		return s.test(APIstub, args)
	case "createPrivateCar":
		return s.createPrivateCar(APIstub, args)
	case "readPrivateCar":
		return s.readPrivateCar(APIstub, args)
	case "updatePrivateData":
		return s.updatePrivateData(APIstub, args)
	case "readCarPrivateDetails":
		return s.readCarPrivateDetails(APIstub, args)
	case "createPrivateCarImplicitForOrg1":
		return s.createPrivateCarImplicitForOrg1(APIstub, args)
	case "createPrivateCarImplicitForOrg2":
		return s.createPrivateCarImplicitForOrg2(APIstub, args)
	case "queryPrivateDataHash":
		return s.queryPrivateDataHash(APIstub, args)
	default:
		return shim.Error("Invalid Smart Contract function name.")
	}

	// return shim.Error("Invalid Smart Contract function name.")
}

func (s *SmartContract) queryCar(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 1 {
		return shim.Error("Incorrect number of arguments. Expecting 1")
	}

	carAsBytes, _ := APIstub.GetState(args[0])
	return shim.Success(carAsBytes)
}

func (s *SmartContract) readPrivateCar(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 2 {
		return shim.Error("Incorrect number of arguments. Expecting 2")
	}
	// collectionCars, collectionCarPrivateDetails, _implicit_org_Org1MSP, _implicit_org_Org2MSP
	carAsBytes, err := APIstub.GetPrivateData(args[0], args[1])
	if err != nil {
		jsonResp := "{\"Error\":\"Failed to get private details for " + args[1] + ": " + err.Error() + "\"}"
		return shim.Error(jsonResp)
	} else if carAsBytes == nil {
		jsonResp := "{\"Error\":\"Car private details does not exist: " + args[1] + "\"}"
		return shim.Error(jsonResp)
	}
	return shim.Success(carAsBytes)
}

func (s *SmartContract) readPrivateCarIMpleciteForOrg1(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 1 {
		return shim.Error("Incorrect number of arguments. Expecting 1")
	}

	carAsBytes, _ := APIstub.GetPrivateData("_implicit_org_Org1MSP", args[0])
	return shim.Success(carAsBytes)
}

func (s *SmartContract) readCarPrivateDetails(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 1 {
		return shim.Error("Incorrect number of arguments. Expecting 1")
	}

	carAsBytes, err := APIstub.GetPrivateData("collectionCarPrivateDetails", args[0])

	if err != nil {
		jsonResp := "{\"Error\":\"Failed to get private details for " + args[0] + ": " + err.Error() + "\"}"
		return shim.Error(jsonResp)
	} else if carAsBytes == nil {
		jsonResp := "{\"Error\":\"Marble private details does not exist: " + args[0] + "\"}"
		return shim.Error(jsonResp)
	}
	return shim.Success(carAsBytes)
}

func (s *SmartContract) test(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 1 {
		return shim.Error("Incorrect number of arguments. Expecting 1")
	}

	carAsBytes, _ := APIstub.GetState(args[0])
	return shim.Success(carAsBytes)
}

func (s *SmartContract) initLedger(APIstub shim.ChaincodeStubInterface) sc.Response {
	cars := []Car{
		{Make: "Toyota", Model: "Prius", Color: "blue", OwnerID: "Tomoko", ProductionYear: 2018, VehicleId: "CAR01", DoorNumber: 5, BodyType: "Hatchback", FuelType: "Hybrid", EngineCapacity: 1800, Torque: 130, Transmission: "Automatic", LicensePlate: "XYZ123", RegistrationDate: "2018-06-01", PolicyNumber: "1001", Provider: "Toyota Insurance", CoverageType: "Comprehensive", StartDate: "2018-06-01", EndDate: "2023-06-01", LastInspectDate: "2022-06-01", NextInspectDate: "2023-06-01", InspectStatus: "Pass", GPS: true, Sunroof: false, LastServiceDate: "2022-12-01", ServiceCenter: "Toyota Service Center", UpcomingServiceDue: "2023-06-01", ServiceNotes: "Brake pads replaced."},
		{Make: "Ford", Model: "Mustang", Color: "red", OwnerID: "Brad", ProductionYear: 2020, VehicleId: "CAR02", DoorNumber: 4, BodyType: "Coupe", FuelType: "Gasoline", EngineCapacity: 5000, Torque: 140, Transmission: "Manual", LicensePlate: "ABC456", RegistrationDate: "2020-08-15", PolicyNumber: "1002", Provider: "Ford Insurance", CoverageType: "Comprehensive", StartDate: "2020-08-15", EndDate: "2025-08-15", LastInspectDate: "2023-01-15", NextInspectDate: "2024-01-15", InspectStatus: "Pass", GPS: true, Sunroof: true, LastServiceDate: "2023-06-15", ServiceCenter: "Ford Garage", UpcomingServiceDue: "2024-01-15", ServiceNotes: "Engine tuning done."},
		{Make: "Hyundai", Model: "Tucson", Color: "green", OwnerID: "Jin Soo", ProductionYear: 2019, VehicleId: "CAR03", DoorNumber: 3, BodyType: "SUV", FuelType: "Diesel", EngineCapacity: 2000, Torque: 120, Transmission: "Automatic", LicensePlate: "DEF789", RegistrationDate: "2019-04-20", PolicyNumber: "1003", Provider: "Hyundai Insurance", CoverageType: "Comprehensive", StartDate: "2019-04-20", EndDate: "2024-04-20", LastInspectDate: "2023-04-01", NextInspectDate: "2024-04-01", InspectStatus: "Pass", GPS: true, Sunroof: false, LastServiceDate: "2023-03-20", ServiceCenter: "Hyundai Center", UpcomingServiceDue: "2024-03-20", ServiceNotes: "Tyre alignment."},
		{Make: "Volkswagen", Model: "Passat", Color: "yellow", OwnerID: "Max", ProductionYear: 2017, VehicleId: "CAR04", DoorNumber: 5, BodyType: "Sedan", FuelType: "Gasoline", EngineCapacity: 1600, Torque: 150, Transmission: "Automatic", LicensePlate: "GHI321", RegistrationDate: "2017-09-10", PolicyNumber: "1004", Provider: "Volkswagen Care", CoverageType: "Comprehensive", StartDate: "2017-09-10", EndDate: "2022-09-10", LastInspectDate: "2022-09-01", NextInspectDate: "2023-09-01", InspectStatus: "Pass", GPS: false, Sunroof: false, LastServiceDate: "2022-06-10", ServiceCenter: "VW Garage", UpcomingServiceDue: "2023-06-10", ServiceNotes: "Oil change."},
		{Make: "Tesla", Model: "S", Color: "black", OwnerID: "Adriana", ProductionYear: 2022, VehicleId: "CAR05", DoorNumber: 3, BodyType: "Sedan", FuelType: "Electric", EngineCapacity: 0, Torque: 180, Transmission: "Automatic", LicensePlate: "JKL654", RegistrationDate: "2022-01-01", PolicyNumber: "1005", Provider: "Tesla Insurance", CoverageType: "Comprehensive", StartDate: "2022-01-01", EndDate: "2027-01-01", LastInspectDate: "2022-12-01", NextInspectDate: "2023-12-01", InspectStatus: "Pass", GPS: true, Sunroof: true, LastServiceDate: "2023-01-01", ServiceCenter: "Tesla Service", UpcomingServiceDue: "2024-01-01", ServiceNotes: "Battery inspection done."},
		{Make: "Peugeot", Model: "205", Color: "purple", OwnerID: "Michel", ProductionYear: 2016, VehicleId: "CAR06", DoorNumber: 7, BodyType: "Hatchback", FuelType: "Diesel", EngineCapacity: 1400, Torque: 130, Transmission: "Manual", LicensePlate: "MNO987", RegistrationDate: "2016-03-25", PolicyNumber: "1006", Provider: "Peugeot Assurance", CoverageType: "Comprehensive", StartDate: "2016-03-25", EndDate: "2021-03-25", LastInspectDate: "2020-12-20", NextInspectDate: "2021-12-20", InspectStatus: "Pass", GPS: false, Sunroof: false, LastServiceDate: "2020-12-15", ServiceCenter: "Peugeot Service", UpcomingServiceDue: "2021-12-15", ServiceNotes: "Minor engine repair."},
		{Make: "Chery", Model: "S22L", Color: "white", OwnerID: "Aarav", ProductionYear: 2021, VehicleId: "CAR07", DoorNumber: 4, BodyType: "SUV", FuelType: "Gasoline", EngineCapacity: 1800, Torque: 180, Transmission: "Automatic", LicensePlate: "PQR159", RegistrationDate: "2021-07-10", PolicyNumber: "1007", Provider: "Chery Care", CoverageType: "Comprehensive", StartDate: "2021-07-10", EndDate: "2026-07-10", LastInspectDate: "2022-07-10", NextInspectDate: "2023-07-10", InspectStatus: "Pass", GPS: true, Sunroof: false, LastServiceDate: "2023-07-10", ServiceCenter: "Chery Garage", UpcomingServiceDue: "2024-07-10", ServiceNotes: "Battery replaced."},
		{Make: "Fiat", Model: "Punto", Color: "violet", OwnerID: "Pari", ProductionYear: 2015, VehicleId: "CAR08", DoorNumber: 5, BodyType: "Hatchback", FuelType: "Gasoline", EngineCapacity: 1200, Torque: 120, Transmission: "Manual", LicensePlate: "STU753", RegistrationDate: "2015-10-05", PolicyNumber: "1008", Provider: "Fiat Insurance", CoverageType: "Comprehensive", StartDate: "2015-10-05", EndDate: "2020-10-05", LastInspectDate: "2019-10-05", NextInspectDate: "2020-10-05", InspectStatus: "Pass", GPS: false, Sunroof: false, LastServiceDate: "2020-05-05", ServiceCenter: "Fiat Service", UpcomingServiceDue: "2021-05-05", ServiceNotes: "New tyres added."},
		{Make: "Tata", Model: "Nano", Color: "indigo", OwnerID: "Valeria", ProductionYear: 2014, VehicleId: "CAR09", DoorNumber: 6, BodyType: "Hatchback", FuelType: "Gasoline", EngineCapacity: 624, Torque: 90, Transmission: "Manual", LicensePlate: "VWX852", RegistrationDate: "2014-08-15", PolicyNumber: "1009", Provider: "Tata Insurance", CoverageType: "Third-Party", StartDate: "2014-08-15", EndDate: "2019-08-15", LastInspectDate: "2018-08-15", NextInspectDate: "2019-08-15", InspectStatus: "Pass", GPS: false, Sunroof: false, LastServiceDate: "2019-01-15", ServiceCenter: "Tata Service", UpcomingServiceDue: "2020-01-15", ServiceNotes: "Minor repairs."},
		{Make: "Holden", Model: "Barina", Color: "brown", OwnerID: "Shotaro", ProductionYear: 2013, VehicleId: "CAR10", DoorNumber: 5, BodyType: "Hatchback", FuelType: "Gasoline", EngineCapacity: 1400, Torque: 130, Transmission: "Manual", LicensePlate: "XYZ951", RegistrationDate: "2013-11-20", PolicyNumber: "1010", Provider: "Holden Care", CoverageType: "Comprehensive", StartDate: "2013-11-20", EndDate: "2018-11-20", LastInspectDate: "2017-11-20", NextInspectDate: "2018-11-20", InspectStatus: "Pass", GPS: false, Sunroof: false, LastServiceDate: "2018-06-20", ServiceCenter: "Holden Garage", UpcomingServiceDue: "2019-06-20", ServiceNotes: "Routine check-up."},
	}

	i := 0
	for i < len(cars) {
		carAsBytes, _ := json.Marshal(cars[i])
		APIstub.PutState("CAR"+strconv.Itoa(i), carAsBytes)
		i = i + 1
	}

	return shim.Success(nil)
}

func (s *SmartContract) createPrivateCar(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {
	type carTransientInput struct {
		Make               string `json:"make"`
		Model              string `json:"model"`
		Color              string `json:"color"`
		ProductionYear     int    `json:"production_year"`
		VehicleId          string `json:"vehicle_id"`
		DoorNumber         int    `json:"door_number"`
		BodyType           string `json:"body_type"`
		FuelType           string `json:"fuel_type"`
		EngineCapacity     int    `json:"engine_capacity"`
		Torque             int    `json:"torque"`
		Transmission       string `json:"transmission"`
		LicensePlate       string `json:"license_plate"`
		RegistrationDate   string `json:"registration_date"`
		PolicyNumber       string `json:"policy_number"`
		Provider           string `json:"provider"`
		CoverageType       string `json:"coverage_type"`
		StartDate          string `json:"start_date"`
		EndDate            string `json:"end_date"`
		LastInspectDate    string `json:"last_inspection_date"`
		NextInspectDate    string `json:"next_inspection_date"`
		InspectStatus      string `json:"inspection_status"`
		GPS                bool   `json:"gps"`
		Sunroof            bool   `json:"sunroof"`
		LastServiceDate    string `json:"last_service_date"`
		ServiceCenter      string `json:"service_center"`
		UpcomingServiceDue string `json:"upcoming_service_due"`
		ServiceNotes       string `json:"service_notes"`
		Owner              string `json:"owner"`
		Price              string `json:"price"`
		Address            string `json:"address"`
		ContactNumber      string `json:"contact_number"`
		Email              string `json:"email"`
		Key                string `json:"key"`
	}
	if len(args) != 0 {
		return shim.Error("1111111----Incorrect number of arguments. Private marble data must be passed in transient map.")
	}

	logger.Infof("11111111111111111111111111")

	transMap, err := APIstub.GetTransient()
	if err != nil {
		return shim.Error("222222 -Error getting transient: " + err.Error())
	}

	carDataAsBytes, ok := transMap["car"]
	if !ok {
		return shim.Error("car must be a key in the transient map")
	}
	logger.Infof("********************8   " + string(carDataAsBytes))

	if len(carDataAsBytes) == 0 {
		return shim.Error("333333 -marble value in the transient map must be a non-empty JSON string")
	}

	logger.Infof("2222222")

	var carInput carTransientInput
	err = json.Unmarshal(carDataAsBytes, &carInput)
	if err != nil {
		return shim.Error("44444 -Failed to decode JSON of: " + string(carDataAsBytes) + "Error is : " + err.Error())
	}

	logger.Infof("3333")

	if len(carInput.Make) == 0 {
		return shim.Error("Make field must be a non-empty string")
	}
	if len(carInput.Model) == 0 {
		return shim.Error("model field must be a non-empty string")
	}
	if len(carInput.Color) == 0 {
		return shim.Error("color field must be a non-empty string")
	}
	if carInput.ProductionYear <= 1950 || carInput.ProductionYear > 2025 {
		return shim.Error("ProductionYear must be a valid year later than 1950's.")
	}
	if len(carInput.VehicleId) == 0 {
		return shim.Error("vehicle id field must be a non-empty string")
	}
	if carInput.DoorNumber == 0 {
		return shim.Error("Door Number field must be a non-zero number")
	}
	if len(carInput.BodyType) == 0 {
		return shim.Error("body type field must be a non-empty string")
	}
	if len(carInput.FuelType) == 0 {
		return shim.Error("color field must be a non-empty string")
	}
	if 0 > carInput.EngineCapacity || carInput.EngineCapacity > 5000 {
		return shim.Error("engine capacity field must be a valid hp powers between 0-5000.")
	}
	if (carInput.Torque) == 0 {
		return shim.Error("Torque value field must be a non-zero number")
	}
	if len(carInput.Transmission) == 0 {
		return shim.Error("transmission field must be a non-empty string")
	}
	if len(carInput.LicensePlate) == 0 {
		return shim.Error("license plate field must be a non-empty string")
	}
	if len(carInput.RegistrationDate) == 0 {
		return shim.Error("registration date field must be a non-empty string")
	}
	if len(carInput.PolicyNumber) == 0 {
		return shim.Error("policy number field must be a non-empty string")
	}
	if len(carInput.Provider) == 0 {
		return shim.Error("provider field must be a non-empty string")
	}
	if len(carInput.CoverageType) == 0 {
		return shim.Error("coverage type field must be a non-empty string")
	}
	if len(carInput.StartDate) == 0 {
		return shim.Error("start date field must be a non-empty string")
	}
	if len(carInput.EndDate) == 0 {
		return shim.Error("end date field must be a non-empty string")
	}
	if len(carInput.LastInspectDate) == 0 {
		return shim.Error("last inspect date field must be a non-empty string")
	}
	if len(carInput.NextInspectDate) == 0 {
		return shim.Error("next inspect date field must be a non-empty string")
	}
	if len(carInput.InspectStatus) == 0 {
		return shim.Error("inspect status field must be a non-empty string")
	}
	if len(carInput.LastServiceDate) == 0 {
		return shim.Error("last service date field must be a non-empty string")
	}
	if len(carInput.ServiceCenter) == 0 {
		return shim.Error("service center field must be a non-empty string")
	}
	if len(carInput.UpcomingServiceDue) == 0 {
		return shim.Error("upcoming service due field must be a non-empty string")
	}
	if len(carInput.Owner) == 0 {
		return shim.Error("owner field must be a non-empty string")
	}
	if len(carInput.Price) == 0 {
		return shim.Error("price field must be a non-empty string")
	}
	if len(carInput.Address) == 0 {
		return shim.Error("address field must be a non-empty string")
	}
	if len(carInput.ContactNumber) == 0 {
		return shim.Error("contact number field must be a non-empty string")
	}
	if len(carInput.Email) == 0 {
		return shim.Error("email field must be a non-empty string")
	}
	if len(carInput.Key) == 0 {
		return shim.Error("key field must be a non-empty string")
	}

	logger.Infof("444444")

	// ==== Check if car already exists ====
	carAsBytes, err := APIstub.GetPrivateData("collectionCars", carInput.Key)
	if err != nil {
		return shim.Error("Failed to get marble: " + err.Error())
	} else if carAsBytes != nil {
		fmt.Println("This car already exists: " + carInput.Key)
		return shim.Error("This car already exists: " + carInput.Key)
	}

	logger.Infof("55555")

	var car = Car{Make: carInput.Make, Model: carInput.Model, Color: carInput.Color, OwnerID: carInput.Owner, ProductionYear: carInput.ProductionYear, VehicleId: carInput.VehicleId, DoorNumber: carInput.DoorNumber, BodyType: carInput.BodyType, FuelType: carInput.FuelType, EngineCapacity: carInput.EngineCapacity, Torque: carInput.Torque, Transmission: carInput.Transmission, LicensePlate: carInput.LicensePlate, RegistrationDate: carInput.RegistrationDate, PolicyNumber: carInput.PolicyNumber, Provider: carInput.Provider, CoverageType: carInput.CoverageType, StartDate: carInput.StartDate, EndDate: carInput.EndDate, LastInspectDate: carInput.LastInspectDate, NextInspectDate: carInput.NextInspectDate, InspectStatus: carInput.InspectStatus, GPS: carInput.GPS, Sunroof: carInput.Sunroof, LastServiceDate: carInput.LastServiceDate, ServiceCenter: carInput.ServiceCenter, UpcomingServiceDue: carInput.UpcomingServiceDue, ServiceNotes: carInput.ServiceNotes}

	carAsBytes, err = json.Marshal(car)
	if err != nil {
		return shim.Error(err.Error())
	}
	err = APIstub.PutPrivateData("collectionCars", carInput.Key, carAsBytes)
	if err != nil {
		logger.Infof("6666666")
		return shim.Error(err.Error())
	}

	carPrivateDetails := &carPrivateDetails{Owner: carInput.Owner, Price: carInput.Price, Address: carInput.Address, ContactNumber: carInput.ContactNumber, Email: carInput.Email}

	carPrivateDetailsAsBytes, err := json.Marshal(carPrivateDetails)
	if err != nil {
		logger.Infof("77777")
		return shim.Error(err.Error())
	}

	err = APIstub.PutPrivateData("collectionCarPrivateDetails", carInput.Key, carPrivateDetailsAsBytes)
	if err != nil {
		logger.Infof("888888")
		return shim.Error(err.Error())
	}

	return shim.Success(carAsBytes)
}

func (s *SmartContract) updatePrivateData(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	type carTransientInput struct {
		Owner         string `json:"owner"`
		Price         string `json:"price"`
		Address       string `json:"address"`
		ContactNumber string `json:"contact_number"`
		Email         string `json:"email"`
		Key           string `json:"key"`
	}
	if len(args) != 0 {
		return shim.Error("1111111----Incorrect number of arguments. Private marble data must be passed in transient map.")
	}

	logger.Infof("11111111111111111111111111")

	transMap, err := APIstub.GetTransient()
	if err != nil {
		return shim.Error("222222 -Error getting transient: " + err.Error())
	}

	carDataAsBytes, ok := transMap["car"]
	if !ok {
		return shim.Error("car must be a key in the transient map")
	}
	logger.Infof("********************8   " + string(carDataAsBytes))

	if len(carDataAsBytes) == 0 {
		return shim.Error("333333 -marble value in the transient map must be a non-empty JSON string")
	}

	logger.Infof("2222222")

	var carInput carTransientInput
	err = json.Unmarshal(carDataAsBytes, &carInput)
	if err != nil {
		return shim.Error("44444 -Failed to decode JSON of: " + string(carDataAsBytes) + "Error is : " + err.Error())
	}

	carPrivateDetails := &carPrivateDetails{Owner: carInput.Owner, Price: carInput.Price, Address: carInput.Address, ContactNumber: carInput.ContactNumber, Email: carInput.Email}

	carPrivateDetailsAsBytes, err := json.Marshal(carPrivateDetails)
	if err != nil {
		logger.Infof("77777")
		return shim.Error(err.Error())
	}

	err = APIstub.PutPrivateData("collectionCarPrivateDetails", carInput.Key, carPrivateDetailsAsBytes)
	if err != nil {
		logger.Infof("888888")
		return shim.Error(err.Error())
	}

	return shim.Success(carPrivateDetailsAsBytes)

}

func (s *SmartContract) createCar(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 27 {
		return shim.Error("Incorrect number of arguments. Expecting 27!")
	}

	// Initialize the struct
	var car = Car{
		Make:               args[1],
		Model:              args[2],
		Color:              args[3],
		OwnerID:            args[4],
		ProductionYear:     atoi(args[5]),
		VehicleId:          args[6],
		DoorNumber:         atoi(args[7]),
		BodyType:           args[8],
		FuelType:           args[9],
		EngineCapacity:     atoi(args[10]),
		Torque:             atoi(args[11]),
		Transmission:       args[12],
		LicensePlate:       args[13],
		RegistrationDate:   args[14],
		PolicyNumber:       args[15],
		Provider:           args[16],
		CoverageType:       args[17],
		StartDate:          args[18],
		EndDate:            args[19],
		LastInspectDate:    args[20],
		NextInspectDate:    args[21],
		InspectStatus:      args[22],
		GPS:                args[23] == "true",
		Sunroof:            args[24] == "true",
		LastServiceDate:    args[25],
		ServiceCenter:      args[26],
		UpcomingServiceDue: args[27],
		ServiceNotes:       args[28],
	}

	carAsBytes, _ := json.Marshal(car)
	APIstub.PutState(args[0], carAsBytes)

	indexName := "owner~key"
	colorNameIndexKey, err := APIstub.CreateCompositeKey(indexName, []string{car.OwnerID, args[0]})
	if err != nil {
		return shim.Error(err.Error())
	}
	value := []byte{0x00}
	APIstub.PutState(colorNameIndexKey, value)

	return shim.Success(carAsBytes)
}

func (S *SmartContract) queryCarsByOwner(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 1 {
		return shim.Error("Incorrect number of arguments")
	}
	owner := args[0]

	ownerAndIdResultIterator, err := APIstub.GetStateByPartialCompositeKey("owner~key", []string{owner})
	if err != nil {
		return shim.Error(err.Error())
	}

	defer ownerAndIdResultIterator.Close()

	var i int
	var id string

	var cars []byte
	bArrayMemberAlreadyWritten := false

	cars = append([]byte("["))

	for i = 0; ownerAndIdResultIterator.HasNext(); i++ {
		responseRange, err := ownerAndIdResultIterator.Next()
		if err != nil {
			return shim.Error(err.Error())
		}

		objectType, compositeKeyParts, err := APIstub.SplitCompositeKey(responseRange.Key)
		if err != nil {
			return shim.Error(err.Error())
		}

		id = compositeKeyParts[1]
		assetAsBytes, err := APIstub.GetState(id)

		if bArrayMemberAlreadyWritten == true {
			newBytes := append([]byte(","), assetAsBytes...)
			cars = append(cars, newBytes...)

		} else {
			// newBytes := append([]byte(","), carsAsBytes...)
			cars = append(cars, assetAsBytes...)
		}

		fmt.Printf("Found a asset for index : %s asset id : ", objectType, compositeKeyParts[0], compositeKeyParts[1])
		bArrayMemberAlreadyWritten = true

	}

	cars = append(cars, []byte("]")...)

	return shim.Success(cars)
}

func (s *SmartContract) queryAllCars(APIstub shim.ChaincodeStubInterface) sc.Response {

	startKey := "CAR0"
	endKey := "CAR5000"

	resultsIterator, err := APIstub.GetStateByRange(startKey, endKey)
	if err != nil {
		return shim.Error(err.Error())
	}
	defer resultsIterator.Close()

	// buffer is a JSON array containing QueryResults
	var buffer bytes.Buffer
	buffer.WriteString("[")

	bArrayMemberAlreadyWritten := false
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return shim.Error(err.Error())
		}
		// Add a comma before array members, suppress it for the first array member
		if bArrayMemberAlreadyWritten == true {
			buffer.WriteString(",")
		}
		buffer.WriteString("{\"Key\":")
		buffer.WriteString("\"")
		buffer.WriteString(queryResponse.Key)
		buffer.WriteString("\"")

		buffer.WriteString(", \"Record\":")
		// Record is a JSON object, so we write as-is
		buffer.WriteString(string(queryResponse.Value))
		buffer.WriteString("}")
		bArrayMemberAlreadyWritten = true
	}
	buffer.WriteString("]")

	fmt.Printf("- queryAllCars:\n%s\n", buffer.String())

	return shim.Success(buffer.Bytes())
}

func (s *SmartContract) restictedMethod(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	// get an ID for the client which is guaranteed to be unique within the MSP
	//id, err := cid.GetID(APIstub) -

	// get the MSP ID of the client's identity
	//mspid, err := cid.GetMSPID(APIstub) -

	// get the value of the attribute
	//val, ok, err := cid.GetAttributeValue(APIstub, "attr1") -

	// get the X509 certificate of the client, or nil if the client's identity was not based on an X509 certificate
	//cert, err := cid.GetX509Certificate(APIstub) -

	val, ok, err := cid.GetAttributeValue(APIstub, "role")
	if err != nil {
		// There was an error trying to retrieve the attribute
		shim.Error("Error while retriving attributes")
	}
	if !ok {
		// The client identity does not possess the attribute
		shim.Error("Client identity doesnot posses the attribute")
	}
	// Do something with the value of 'val'
	if val != "approver" {
		fmt.Println("Attribute role: " + val)
		return shim.Error("Only user with role as APPROVER have access this method!")
	} else {
		if len(args) != 1 {
			return shim.Error("Incorrect number of arguments. Expecting 1")
		}

		carAsBytes, _ := APIstub.GetState(args[0])
		return shim.Success(carAsBytes)
	}

}

func (s *SmartContract) changeCarOwner(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 2 {
		return shim.Error("Incorrect number of arguments. Expecting 2")
	}

	carAsBytes, _ := APIstub.GetState(args[0])
	car := Car{}

	json.Unmarshal(carAsBytes, &car)
	car.OwnerID = args[1]

	carAsBytes, _ = json.Marshal(car)
	APIstub.PutState(args[0], carAsBytes)

	return shim.Success(carAsBytes)
}

func (t *SmartContract) getHistoryForAsset(stub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) < 1 {
		return shim.Error("Incorrect number of arguments. Expecting 1")
	}

	carName := args[0]

	resultsIterator, err := stub.GetHistoryForKey(carName)
	if err != nil {
		return shim.Error(err.Error())
	}
	defer resultsIterator.Close()

	// buffer is a JSON array containing historic values for the marble
	var buffer bytes.Buffer
	buffer.WriteString("[")

	bArrayMemberAlreadyWritten := false
	for resultsIterator.HasNext() {
		response, err := resultsIterator.Next()
		if err != nil {
			return shim.Error(err.Error())
		}
		// Add a comma before array members, suppress it for the first array member
		if bArrayMemberAlreadyWritten == true {
			buffer.WriteString(",")
		}
		buffer.WriteString("{\"TxId\":")
		buffer.WriteString("\"")
		buffer.WriteString(response.TxId)
		buffer.WriteString("\"")

		buffer.WriteString(", \"Value\":")
		// if it was a delete operation on given key, then we need to set the
		//corresponding value null. Else, we will write the response.Value
		//as-is (as the Value itself a JSON marble)
		if response.IsDelete {
			buffer.WriteString("null")
		} else {
			buffer.WriteString(string(response.Value))
		}

		buffer.WriteString(", \"Timestamp\":")
		buffer.WriteString("\"")
		buffer.WriteString(time.Unix(response.Timestamp.Seconds, int64(response.Timestamp.Nanos)).String())
		buffer.WriteString("\"")

		buffer.WriteString(", \"IsDelete\":")
		buffer.WriteString("\"")
		buffer.WriteString(strconv.FormatBool(response.IsDelete))
		buffer.WriteString("\"")

		buffer.WriteString("}")
		bArrayMemberAlreadyWritten = true
	}
	buffer.WriteString("]")

	fmt.Printf("- getHistoryForAsset returning:\n%s\n", buffer.String())

	return shim.Success(buffer.Bytes())
}

func (s *SmartContract) createPrivateCarImplicitForOrg1(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 27 {
		return shim.Error("Incorrect arguments. Expecting 27 arguments")
	}

	var car = Car{
		Make:               args[1],
		Model:              args[2],
		Color:              args[3],
		OwnerID:            args[4],
		ProductionYear:     atoi(args[5]),
		VehicleId:          args[6],
		DoorNumber:         atoi(args[7]),
		BodyType:           args[8],
		FuelType:           args[9],
		EngineCapacity:     atoi(args[10]),
		Torque:             atoi(args[11]),
		Transmission:       args[12],
		LicensePlate:       args[13],
		RegistrationDate:   args[14],
		PolicyNumber:       args[15],
		Provider:           args[16],
		CoverageType:       args[17],
		StartDate:          args[18],
		EndDate:            args[19],
		LastInspectDate:    args[20],
		NextInspectDate:    args[21],
		InspectStatus:      args[22],
		GPS:                args[23] == "true",
		Sunroof:            args[24] == "true",
		LastServiceDate:    args[25],
		ServiceCenter:      args[26],
		UpcomingServiceDue: args[27],
		ServiceNotes:       args[28],
	}

	carAsBytes, _ := json.Marshal(car)
	// APIstub.PutState(args[0], carAsBytes)

	err := APIstub.PutPrivateData("_implicit_org_Org1MSP", args[0], carAsBytes)
	if err != nil {
		return shim.Error("Failed to add asset: " + args[0])
	}
	return shim.Success(carAsBytes)
}

func (s *SmartContract) createPrivateCarImplicitForOrg2(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 27 {
		return shim.Error("Incorrect arguments. Expecting 27 arguments")
	}

	var car = Car{
		Make:               args[1],
		Model:              args[2],
		Color:              args[3],
		OwnerID:            args[4],
		ProductionYear:     atoi(args[5]),
		VehicleId:          args[6],
		DoorNumber:         atoi(args[7]),
		BodyType:           args[8],
		FuelType:           args[9],
		EngineCapacity:     atoi(args[10]),
		Transmission:       args[11],
		LicensePlate:       args[12],
		RegistrationDate:   args[13],
		PolicyNumber:       args[14],
		Provider:           args[15],
		CoverageType:       args[16],
		StartDate:          args[17],
		EndDate:            args[18],
		LastInspectDate:    args[19],
		NextInspectDate:    args[20],
		InspectStatus:      args[21],
		GPS:                args[22] == "true",
		Sunroof:            args[23] == "true",
		LastServiceDate:    args[24],
		ServiceCenter:      args[25],
		UpcomingServiceDue: args[26],
		ServiceNotes:       args[27],
	}

	carAsBytes, _ := json.Marshal(car)
	APIstub.PutState(args[0], carAsBytes)

	err := APIstub.PutPrivateData("_implicit_org_Org2MSP", args[0], carAsBytes)
	if err != nil {
		return shim.Error("Failed to add asset: " + args[0])
	}
	return shim.Success(carAsBytes)
}

func (s *SmartContract) queryPrivateDataHash(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {

	if len(args) != 2 {
		return shim.Error("Incorrect number of arguments. Expecting 2")
	}
	carAsBytes, _ := APIstub.GetPrivateDataHash(args[0], args[1])
	return shim.Success(carAsBytes)
}

// func (s *SmartContract) CreateCarAsset(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {
// 	if len(args) != 1 {
// 		return shim.Error("Incorrect number of arguments. Expecting 1")
// 	}

// 	var car Car
// 	err := json.Unmarshal([]byte(args[0]), &car)
// 	if err != nil {
// 		return shim.Error(err.Error())
// 	}

// 	carAsBytes, err := json.Marshal(car)
// 	if err != nil {
// 		return shim.Error(err.Error())
// 	}

// 	err = APIstub.PutState(car.ID, carAsBytes)
// 	if err != nil {
// 		return shim.Error(err.Error())
// 	}

// 	return shim.Success(nil)
// }

// func (s *SmartContract) addBulkAsset(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {
// 	logger.Infof("Function addBulkAsset called and length of arguments is:  %d", len(args))
// 	if len(args) >= 500 {
// 		logger.Errorf("Incorrect number of arguments in function CreateAsset, expecting less than 500, but got: %b", len(args))
// 		return shim.Error("Incorrect number of arguments, expecting 2")
// 	}

// 	var eventKeyValue []string

// 	for i, s := range args {

// 		key :=s[0];
// 		var car = Car{Make: s[1], Model: s[2], Colour: s[3], Owner: s[4]}

// 		eventKeyValue = strings.SplitN(s, "#", 3)
// 		if len(eventKeyValue) != 3 {
// 			logger.Errorf("Error occured, Please make sure that you have provided the array of strings and each string should be  in \"EventType#Key#Value\" format")
// 			return shim.Error("Error occured, Please make sure that you have provided the array of strings and each string should be  in \"EventType#Key#Value\" format")
// 		}

// 		assetAsBytes := []byte(eventKeyValue[2])
// 		err := APIstub.PutState(eventKeyValue[1], assetAsBytes)
// 		if err != nil {
// 			logger.Errorf("Error coocured while putting state for asset %s in APIStub, error: %s", eventKeyValue[1], err.Error())
// 			return shim.Error(err.Error())
// 		}
// 		// logger.infof("Adding value for ")
// 		fmt.Println(i, s)

// 		indexName := "Event~Id"
// 		eventAndIDIndexKey, err2 := APIstub.CreateCompositeKey(indexName, []string{eventKeyValue[0], eventKeyValue[1]})

// 		if err2 != nil {
// 			logger.Errorf("Error coocured while putting state in APIStub, error: %s", err.Error())
// 			return shim.Error(err2.Error())
// 		}

// 		value := []byte{0x00}
// 		err = APIstub.PutState(eventAndIDIndexKey, value)
// 		if err != nil {
// 			logger.Errorf("Error coocured while putting state in APIStub, error: %s", err.Error())
// 			return shim.Error(err.Error())
// 		}
// 		// logger.Infof("Created Composite key : %s", eventAndIDIndexKey)

// 	}

// 	return shim.Success(nil)
// }

//---------------------------------------------------------------------
//------------------The new codes added STARTS HERE--------------------
//---------------------------------------------------------------------

type User struct {
	ID             string   `json:"id"`   // cid.GetID(APIstub)
	Role           int      `json:"role"` // "1" individual , "2" insurance , "3" authority
	Name           string   `json:"name"`
	Surname        string   `json:"surname"`
	Email          string   `json:"email"`
	VehicleIDList  []string `json:"vehicleIdList,omitempty"`  // only individuals
	CompanyID      string   `json:"companyId,omitempty"`      // only insurance firms
	OrganisationID string   `json:"organisationId,omitempty"` // only authorities
	Permissions    []string `json:"permissions,omitempty"`    // only authorities
	CreatedAt      int64    `json:"createdAt"`
}

func (s *SmartContract) showCarDetailsIndiviuals(APIstub shim.ChaincodeStubInterface, args []string) sc.Response {
	// 1. Role attribute’unu al
	val, ok, err := cid.GetAttributeValue(APIstub, "role")
	if err != nil {
		return shim.Error("Attribute alınırken hata: " + err.Error())
	}
	if !ok {
		return shim.Error("Role attribute bulunamadı")
	}
	if val != "1" {
		return shim.Error("Yetkisiz: sadece bireysel kullanıcılar erişebilir")
	}

	// 2. ClientID’yi al
	clientID, err := cid.GetID(APIstub)
	if err != nil {
		return shim.Error("ClientID alınamadı: " + err.Error())
	}

	// 3. Kendi User kaydını çek
	userKey, err := APIstub.CreateCompositeKey("User", []string{clientID})
	if err != nil {
		return shim.Error("User anahtarı oluşturulamadı: " + err.Error())
	}
	userBytes, err := APIstub.GetState(userKey)
	if err != nil {
		return shim.Error("User verisi okunamadı: " + err.Error())
	}
	if userBytes == nil {
		return shim.Error("User kaydı bulunamadı")
	}

	var user User
	if err := json.Unmarshal(userBytes, &user); err != nil {
		return shim.Error("User JSON parse hatası: " + err.Error())
	}

	// 4. VehicleIDList içindeki her aracı getir, sahibini kontrol et
	var cars []Car
	for _, vid := range user.VehicleIDList {
		// Car key’i (eğer composite key kullanıyorsanız)
		carKey, err := APIstub.CreateCompositeKey("Car", []string{vid})
		if err != nil {
			return shim.Error("Car anahtarı oluşturulamadı: " + err.Error())
		}
		carBytes, err := APIstub.GetState(carKey)
		if err != nil {
			return shim.Error("Car verisi okunamadı for ID " + vid + ": " + err.Error())
		}
		if carBytes == nil {
			// Bulunamayan ID’leri atlamak isterseniz continue, yoksa hata da dönebilirsiniz
			continue
		}

		var car Car
		if err := json.Unmarshal(carBytes, &car); err != nil {
			return shim.Error("Car JSON parse hatası for ID " + vid + ": " + err.Error())
		}
		// Sahibin gerçekten bu kullanıcı olduğundan emin ol
		if car.OwnerID != clientID {
			return shim.Error(fmt.Sprintf("Yetkisiz: Car %s size ait değil", vid))
		}

		cars = append(cars, car)
	}

	// 5. Sonuçları JSON olarak dön
	resultBytes, err := json.Marshal(cars)
	if err != nil {
		return shim.Error("Sonuç JSON serialize edilemedi: " + err.Error())
	}
	return shim.Success(resultBytes)
}

//---------------------------------------------------------------------
//------------------The new codes added ENDS HERE----------------------
//---------------------------------------------------------------------

// The main function is only relevant in unit test mode. Only included here for completeness.
func main() {

	// Create a new Smart Contract
	err := shim.Start(new(SmartContract))
	if err != nil {
		fmt.Printf("Error creating new Smart Contract: %s", err)
	}
}
