#!/bin/bash

# Global Variables
export CORE_PEER_TLS_ENABLED=true
export ORDERER_CA=${PWD}/artifacts/channel/crypto-config/ordererOrganizations/orderer.com/orderers/orderer.orderer.com/msp/tlscacerts/tlsca.orderer.com-cert.pem

# Org1 - sigorta
export PEER0_ORG1_CA=${PWD}/artifacts/channel/crypto-config/peerOrganizations/org1.sigorta.com/peers/peer0.org1.sigorta.com/tls/ca.crt
# Org2 - Sanayi Odası
export PEER0_ORG2_CA=${PWD}/artifacts/channel/crypto-config/peerOrganizations/org2.trafik.com/peers/peer0.org2.trafik.com/tls/ca.crt
# Org3 - User Organization 3
export PEER0_ORG3_CA=${PWD}/artifacts/channel/crypto-config/peerOrganizations/org3.user.com/peers/peer0.org3.user.com/tls/ca.crt
# Org4 - User Organization 4
export PEER0_ORG4_CA=${PWD}/artifacts/channel/crypto-config/peerOrganizations/org4.user.com/peers/peer0.org4.user.com/tls/ca.crt

export FABRIC_CFG_PATH=${PWD}/artifacts/channel/config/
export PRIVATE_DATA_CONFIG=${PWD}/artifacts/private-data/collections_config.json
export CHANNEL_NAME="vehiclechannel"
export CC_NAME="vehiclecc"
export CC_VERSION="1"
export CC_SRC_PATH="./artifacts/src/github.com/new_fabcar"
export CC_RUNTIME_LANGUAGE="golang"

# Functions for setting peer environment variables

setGlobalsForPeer0Org1() {
    export CORE_PEER_LOCALMSPID="Org1MSP"
    export CORE_PEER_TLS_ROOTCERT_FILE=$PEER0_ORG1_CA
    export CORE_PEER_MSPCONFIGPATH=${PWD}/artifacts/channel/crypto-config/peerOrganizations/org1.sigorta.com/users/Admin@org1.sigorta.com/msp
    export CORE_PEER_ADDRESS=localhost:7051
}

setGlobalsForPeer0Org2() {
    export CORE_PEER_LOCALMSPID="Org2MSP"
    export CORE_PEER_TLS_ROOTCERT_FILE=$PEER0_ORG2_CA
    export CORE_PEER_MSPCONFIGPATH=${PWD}/artifacts/channel/crypto-config/peerOrganizations/org2.trafik.com/users/Admin@org2.trafik.com/msp
    export CORE_PEER_ADDRESS=localhost:9051
}

setGlobalsForPeer0Org3() {
    export CORE_PEER_LOCALMSPID="Org3MSP"
    export CORE_PEER_TLS_ROOTCERT_FILE=$PEER0_ORG3_CA
    export CORE_PEER_MSPCONFIGPATH=${PWD}/artifacts/channel/crypto-config/peerOrganizations/org3.user.com/users/Admin@org3.user.com/msp
    export CORE_PEER_ADDRESS=localhost:11051
}

setGlobalsForPeer0Org4() {
    export CORE_PEER_LOCALMSPID="Org4MSP"
    export CORE_PEER_TLS_ROOTCERT_FILE=$PEER0_ORG4_CA
    export CORE_PEER_MSPCONFIGPATH=${PWD}/artifacts/channel/crypto-config/peerOrganizations/org4.user.com/users/Admin@org4.user.com/msp
    export CORE_PEER_ADDRESS=localhost:13051
}

presetup() {
    echo Vendoring Go dependencies ...
    pushd ./artifacts/src/github.com/new_fabcar
    GO111MODULE=on go mod vendor
    popd
    echo Finished vendoring Go dependencies
}

# Package Chaincode
packageChaincode() {
    rm -rf ${CC_NAME}.tar.gz
    setGlobalsForPeer0Org1
    peer lifecycle chaincode package ${CC_NAME}.tar.gz \
        --path ${CC_SRC_PATH} \
        --lang ${CC_RUNTIME_LANGUAGE} \
        --label ${CC_NAME}_${CC_VERSION}
    echo "✅ Chaincode packaged successfully."
}

# Install Chaincode on All 4 Organizations
installChaincode() {
    for PEER in setGlobalsForPeer0Org1 setGlobalsForPeer0Org2 setGlobalsForPeer0Org3 setGlobalsForPeer0Org4
    do
        $PEER
        peer lifecycle chaincode install ${CC_NAME}.tar.gz
        echo "✅ Chaincode installed on $(echo $PEER | cut -d'_' -f2)"
    done
}

# Query Installed Chaincode
queryInstalled() {
    setGlobalsForPeer0Org1
    peer lifecycle chaincode queryinstalled >&log.txt
    PACKAGE_ID=$(grep "${CC_NAME}_${CC_VERSION}" log.txt | awk -F "Package ID: " '{print $2}' | awk -F ", Label:" '{print $1}')
    echo "🛠 Package ID: ${PACKAGE_ID}"
}

# Approve Chaincode for Each Organization
approveChaincode() {
    for PEER in setGlobalsForPeer0Org1 setGlobalsForPeer0Org2 setGlobalsForPeer0Org3 setGlobalsForPeer0Org4
    do
        $PEER
        peer lifecycle chaincode approveformyorg -o localhost:7050 --ordererTLSHostnameOverride orderer.orderer.com --tls $CORE_PEER_TLS_ENABLED --cafile $ORDERER_CA \
            --channelID $CHANNEL_NAME --name ${CC_NAME} --version ${CC_VERSION} --init-required \
            --package-id ${PACKAGE_ID} --sequence ${CC_VERSION} --collections-config $PRIVATE_DATA_CONFIG
        echo "✅ Chaincode approved by $(echo $PEER | cut -d'_' -f2)"
    done
}

# Commit Chaincode Definition
commitChaincode() {
    setGlobalsForPeer0Org1
    peer lifecycle chaincode commit -o localhost:7050 --ordererTLSHostnameOverride orderer.orderer.com \
        --tls $CORE_PEER_TLS_ENABLED --cafile $ORDERER_CA --channelID $CHANNEL_NAME --name ${CC_NAME} --version ${CC_VERSION} \
        --sequence ${CC_VERSION} --init-required --collections-config $PRIVATE_DATA_CONFIG \
        --peerAddresses localhost:7051 --tlsRootCertFiles $PEER0_ORG1_CA \
        --peerAddresses localhost:9051 --tlsRootCertFiles $PEER0_ORG2_CA \
        --peerAddresses localhost:11051 --tlsRootCertFiles $PEER0_ORG3_CA \
        --peerAddresses localhost:13051 --tlsRootCertFiles $PEER0_ORG4_CA
    echo "✅ Chaincode committed successfully."
}

# Initialize Chaincode
invokeInit() {
    setGlobalsForPeer0Org1
    peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.orderer.com \
        --tls $CORE_PEER_TLS_ENABLED --cafile $ORDERER_CA -C $CHANNEL_NAME -n ${CC_NAME} \
        --peerAddresses localhost:7051 --tlsRootCertFiles $PEER0_ORG1_CA \
        --peerAddresses localhost:9051 --tlsRootCertFiles $PEER0_ORG2_CA \
        --peerAddresses localhost:11051 --tlsRootCertFiles $PEER0_ORG3_CA \
        --peerAddresses localhost:13051 --tlsRootCertFiles $PEER0_ORG4_CA \
        --isInit -c '{"Args":[]}'
    echo "✅ Chaincode initialized."
}

# Add and Query Vehicle Certificates & Insurance Policies
addVehicleCertificate() {
    setGlobalsForPeer0Org1
    peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.orderer.com \
        --tls $CORE_PEER_TLS_ENABLED --cafile $ORDERER_CA -C $CHANNEL_NAME -n ${CC_NAME} \
        -c '{"Args":["AddVehicleCertificate","CAR555", "JaneDoe", "Tesla", "Model 3", "Electric", "2023", "654321", "true"]}'
    echo "✅ Vehicle certificate added."
}

queryVehicleCertificate() {
    setGlobalsForPeer0Org3
    peer chaincode query -C $CHANNEL_NAME -n ${CC_NAME} -c '{"Args":["GetVehicleCertificate","CAR555"]}'
}

# **Execute the Full Deployment & Transactions**
#presetup
#packageChaincode
#installChaincode
#queryInstalled
# approveChaincode
# commitChaincode
#invokeInit
# addVehicleCertificate
# queryVehicleCertificate
setGlobalsForPeer0Org1
fabric-ca-client identity list --id alperen