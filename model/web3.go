package model

import (
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

type web3Service struct {
	// client *ethclient.Client
}

type Web3Service interface {
	VerifySignature(address, data, signatureData string) bool
}

func NewWeb3Service(gateway string) (Web3Service, error) {
	// client, err := ethclient.Dial(gateway)
	// if err != nil {
	// 	return web3Service{}, err
	// }

	return web3Service{
		// client: client,
	}, nil
}

// https://gist.github.com/dcb9/385631846097e1f59e3cba3b1d42f3ed#file-eth_sign_verify-go
func (w web3Service) VerifySignature(address, data, signatureData string) bool {
	sig := hexutil.MustDecode(signatureData)
	msg := accounts.TextHash([]byte(data))
	sig[crypto.RecoveryIDOffset] -= 27
	recovered, err := crypto.SigToPub(msg, sig)
	if err != nil {
		return false
	}
	recoveredAddr := crypto.PubkeyToAddress(*recovered)
	return address == recoveredAddr.Hex()
}
