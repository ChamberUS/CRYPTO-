package cmd

import (
	"encoding/json"
	"github.com/buynnex-corp/byx/app"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/types/module"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	genutilcli "github.com/cosmos/cosmos-sdk/x/genutil/client/cli"
	"github.com/spf13/cobra"
)

type canonicalBankBasic struct{ module.AppModuleBasic }

func (b canonicalBankBasic) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	return app.CanonicalBankGenesis(cdc, b.AppModuleBasic.(module.HasGenesisBasics).DefaultGenesis(cdc))
}

func (b canonicalBankBasic) ValidateGenesis(cdc codec.JSONCodec, tx client.TxEncodingConfig, raw json.RawMessage) error {
	return b.AppModuleBasic.(module.HasGenesisBasics).ValidateGenesis(cdc, tx, raw)
}

func canonicalInitCmd(basic module.BasicManager) *cobra.Command {
	copy := make(module.BasicManager, len(basic))
	for name, mod := range basic {
		copy[name] = mod
	}
	copy[banktypes.ModuleName] = canonicalBankBasic{copy[banktypes.ModuleName]}
	cmd := genutilcli.InitCmd(copy, app.DefaultNodeHome)
	cmd.Flags().Lookup(flags.FlagChainID).DefValue = app.CanonicalChainID
	if err := cmd.Flags().Set(flags.FlagChainID, app.CanonicalChainID); err != nil {
		panic(err)
	}
	return cmd
}
