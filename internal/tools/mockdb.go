package tools

import (
	"time"
)

type mockDB struct{}

var mockLoginDetails = map[string]LoginDetails{
	
	"Vano": {
		AuthToken: "696969V",
		Username: "Vaniko",
	},

	"Vileni": {
		AuthToken: "1290KTM",
		Username: "Vilen",
	},

	"Machexa": {
		AuthToken: "696969M",
		Username: "Machex",
	},

}

var mockCoinDetails = map[string]CoinDetails{

	"Vano": {
		Coins: 206954,
		Username: "Vaniko",
	},

	"Vileni": {
		Coins: 0,
		Username: "Vilen",
	},

	"Machexa": {
		Coins: 21700,
		Username: "Machex",
	},

}

func (d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	
	time.Sleep(time.Second * 1)

	var clientData = LoginDetails{}
	clientData, ok := mockLoginDetails[username]
	if !ok{
		return nil
	}
	return &clientData
}

func (d *mockDB) GetUserCoins(username string) *CoinDetails {
	
	time.Sleep(time.Second * 1)

	var clientData = CoinDetails{}
	clientData, ok := mockCoinDetails[username]
	if !ok{
		return nil
	}
	return &clientData
}

func (d *mockDB) SetupDatabase() error {
	return nil
}