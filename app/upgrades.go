package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmath "cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"
	upgradetypes "cosmossdk.io/x/upgrade/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"

	exchangetypes "github.com/buynnex-corp/byx/x/exchange/types"
)

// UpgradeExchange liga o módulo de livro de ofertas (x/exchange) numa rede que já está rodando.
const UpgradeExchange = "v2-exchange"

// TestQuoteDenom é o dólar de TESTE das devnets. Não tem valor e nunca existe numa rede real.
const TestQuoteDenom = "utusdc"

// exchangeSeed vem do campo info do plano. Só uma devnet o preenche: sem ele a atualização apenas liga o módulo, sem criar moeda nem par.
type exchangeSeed struct {
	// Quem recebe o tUSDC de teste criado (endereço byx1…).
	TusdcTo string `json:"tusdc_to"`
	// Quanto criar, em utusdc.
	TusdcAmount string `json:"tusdc_amount"`
}

// maxTestQuote: 100 milhões de tUSDC é o máximo que a semente pode criar.
var maxTestQuote = sdkmath.NewInt(100_000_000_000_000)

func (app *App) registerUpgrades() {
	app.UpgradeKeeper.SetUpgradeHandler(UpgradeExchange, func(ctx context.Context, plan upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
		// o módulo novo não está em fromVM: RunMigrations roda o InitGenesis padrão dele (parâmetros e ids)
		vm, err := app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(plan.Info) == "" {
			return vm, nil
		}
		return vm, app.seedTestExchange(ctx, plan.Info)
	})

	info, err := app.UpgradeKeeper.ReadUpgradeInfoFromDisk()
	if err != nil {
		panic(fmt.Errorf("read upgrade info: %w", err))
	}
	if info.Name == UpgradeExchange && !app.UpgradeKeeper.IsSkipHeight(info.Height) {
		app.SetStoreLoader(upgradetypes.UpgradeStoreLoader(info.Height, &storetypes.StoreUpgrades{Added: []string{exchangetypes.StoreKey}}))
	}
}

// seedTestExchange cria o tUSDC de teste (pela conta do x/mint, a única que pode criar moeda) e o par BYX/tUSDC.
func (app *App) seedTestExchange(ctx context.Context, raw string) error {
	var seed exchangeSeed
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&seed); err != nil {
		return fmt.Errorf("upgrade info: %w", err)
	}
	to, err := sdk.AccAddressFromBech32(seed.TusdcTo)
	if err != nil {
		return fmt.Errorf("tusdc_to: %w", err)
	}
	amount, ok := sdkmath.NewIntFromString(seed.TusdcAmount)
	if !ok || !amount.IsPositive() || amount.GT(maxTestQuote) {
		return fmt.Errorf("tusdc_amount must be 1..%s", maxTestQuote)
	}
	if app.BankKeeper.HasSupply(ctx, TestQuoteDenom) {
		return fmt.Errorf("%s already exists", TestQuoteDenom)
	}
	c := sdk.NewCoins(sdk.NewCoin(TestQuoteDenom, amount))
	if err := app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, c); err != nil {
		return err
	}
	if err := app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, to, c); err != nil {
		return err
	}
	app.BankKeeper.SetDenomMetaData(ctx, banktypes.Metadata{
		Description: "Dólar de TESTE da devnet BYX. Não tem valor e não é USDC.",
		DenomUnits:  []*banktypes.DenomUnit{{Denom: TestQuoteDenom, Exponent: 0}, {Denom: "tUSDC", Exponent: 6}},
		Base:        TestQuoteDenom,
		Display:     "tUSDC",
		Name:        "Test USDC (devnet)",
		Symbol:      "tUSDC",
	})
	_, err = app.ExchangeKeeper.CreateMarket(ctx, exchangetypes.Market{BaseDenom: "ubyx", QuoteDenom: TestQuoteDenom,
		LotSize: 1000, TickSize: 1000, PriceScale: 1_000_000, MinNotional: 100_000})
	return err
}
