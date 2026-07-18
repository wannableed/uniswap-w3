package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"

	"uniswap/internal/Erc20"
	factory "uniswap/internal/IUniswapV3Factory"
	"uniswap/internal/MathHelpers"
	positions "uniswap/internal/NonfungiblePositionManager"
	"uniswap/internal/Uniswapv3"
)

// Ethereum mainnet.
const (
	uniswapV3FactoryAddr   = "0x1F98431c8aD98523631AE4a59f267346ea31F984"
	nftPositionManagerAddr = "0xC36442b4a4522E871399CD717aBDD847Ab11FE88"
	LpAddress              = "0x4e68ccd3e89f51c3074ca5072bbac773960dfa36"
	positionID             = "1255261"
)

type AmountType = *big.Int
type PriceType = *big.Int

type LPInfo struct {
	LpProvider       string
	LpNetwork        string
	LpAddress        string
	Currency0Address string
	Currency1Address string
	Currency0        string
	Currency1        string
	FeeTier          int64
}

type LPPositionInfo struct {
	LPAddress          string
	LPFee              uint64
	Amount0            AmountType
	Asset0Address      string
	Asset0Decimals     uint8
	Amount1            AmountType
	Asset1Address      string
	Asset1Decimals     uint8
	CurrentPrice       string
	CurrentPriceX96    PriceType
	LeftRangePrice     string
	LeftRangePriceX96  PriceType
	RightRangePrice    string
	RightRangePriceX96 PriceType
}

type TokenAmounts struct {
	Amount0   AmountType
	Decimals0 uint8
	Amount1   AmountType
	Decimals1 uint8
}

func (l *LPInfo) String() string {
	return fmt.Sprintf("%s/%s/%d", l.Currency0, l.Currency1, l.FeeTier)
}

type LPWatcher interface {
	GetLPInfo(lpAddress string) (*LPInfo, error)
	GetLPTotalAssets(lpAddress string) (*TokenAmounts, error)
	GetLPPositionInfo(positionID string) (*LPPositionInfo, error)
	GetUnclaimedFees(positionID string) (*TokenAmounts, error)
}

type Watcher struct {
	lpWatcher LPWatcher
}

func main() {
	watcher := &Watcher{}

	_, err := watcher.GetLPInfo(LpAddress)
	if err != nil {
		log.Fatal(err)
	}

	_, err = watcher.GetLPTotalAssets(LpAddress)
	if err != nil {
		log.Fatal(err)
	}

	_, err = watcher.GetLPPositionInfo(positionID)
	if err != nil {
		log.Fatal(err)
	}

	_, err = watcher.GetUnclaimedFees(positionID)
	if err != nil {
		log.Fatal(err)
	}
}

func (l *Watcher) getClient() (*ethclient.Client, error) {
	client, err := ethclient.Dial("https://eth-mainnet.g.alchemy.com/v2/nfh9bnKf7wnXCbt1C9pa9")
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (l *Watcher) getPoolByLPAddress(client *ethclient.Client, lpAddress string) (common.Address, *Uniswapv3.Uniswapv3, error) {
	poolAddress := common.HexToAddress(lpAddress)
	pool, err := Uniswapv3.NewUniswapv3(poolAddress, client)
	if err != nil {
		return common.Address{}, nil, err
	}
	return poolAddress, pool, nil
}

func (l *Watcher) getTokenContracts(client *ethclient.Client, pool *Uniswapv3.Uniswapv3) (common.Address, common.Address, *Erc20.ERC20, *Erc20.ERC20, error) {
	token0Addr, err := pool.Token0(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		return common.Address{}, common.Address{}, nil, nil, err
	}

	token1Addr, err := pool.Token1(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		return common.Address{}, common.Address{}, nil, nil, err
	}

	erc20Token0, err := Erc20.NewERC20(token0Addr, client)
	if err != nil {
		return common.Address{}, common.Address{}, nil, nil, err
	}

	erc20Token1, err := Erc20.NewERC20(token1Addr, client)
	if err != nil {
		return common.Address{}, common.Address{}, nil, nil, err
	}

	return token0Addr, token1Addr, erc20Token0, erc20Token1, nil
}

func (l *Watcher) parsePositionID(positionID string) (*big.Int, error) {
	tokenId, ok := new(big.Int).SetString(positionID, 10)
	if !ok {
		return nil, fmt.Errorf("invalid positionID: %s", positionID)
	}
	return tokenId, nil
}

func (l *Watcher) GetLPInfo(lpAddress string) (*LPInfo, error) {
	client, err := l.getClient()
	if err != nil {
		return nil, err
	}

	poolAddress, pool, err := l.getPoolByLPAddress(client, lpAddress)
	if err != nil {
		return nil, err
	}

	token0Addr, token1Addr, erc20Token0, erc20Token1, err := l.getTokenContracts(client, pool)
	if err != nil {
		return nil, err
	}

	feeTier, err := pool.Fee(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		return nil, err
	}

	symbol0, err := erc20Token0.Symbol(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		return nil, err
	}

	symbol1, err := erc20Token1.Symbol(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		return nil, err
	}
	lPInfo := &LPInfo{

		LpProvider:       "uniswap3",
		LpNetwork:        "ethereum",
		LpAddress:        poolAddress.Hex(),
		Currency0Address: token0Addr.Hex(),
		Currency1Address: token1Addr.Hex(),
		FeeTier:          feeTier.Int64(),
		Currency1:        symbol1,
		Currency0:        symbol0,
	}

	b, _ := json.MarshalIndent(lPInfo, "", "  ")
	fmt.Println("структура LPInfo:")
	fmt.Println(string(b))

	return lPInfo, nil

}

func (l *Watcher) GetLPTotalAssets(lpAddress string) (*TokenAmounts, error) {
	client, err := l.getClient()
	if err != nil {
		return nil, err
	}

	poolAddress, pool, err := l.getPoolByLPAddress(client, lpAddress)
	if err != nil {
		return nil, err
	}

	_, _, erc20Token0, erc20Token1, err := l.getTokenContracts(client, pool)
	if err != nil {
		return nil, err
	}

	decimals0, err := erc20Token0.Decimals(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	decimals1, err := erc20Token1.Decimals(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	amount0, err := erc20Token0.BalanceOf(&bind.CallOpts{}, poolAddress)
	if err != nil {
		return nil, err
	}

	amount1, err := erc20Token1.BalanceOf(&bind.CallOpts{}, poolAddress)
	if err != nil {
		return nil, err
	}

	tokenAmounts := &TokenAmounts{
		Amount0:   amount0,
		Decimals0: decimals0,
		Amount1:   amount1,
		Decimals1: decimals1,
	}

	b, _ := json.MarshalIndent(tokenAmounts, "", "  ")
	fmt.Println("структура tokenAmounts:")
	fmt.Println(string(b))

	return tokenAmounts, nil
}

func (l *Watcher) GetLPPositionInfo(positionID string) (*LPPositionInfo, error) {
	client, err := l.getClient()
	if err != nil {
		return nil, err
	}

	managerAddress := common.HexToAddress(nftPositionManagerAddr)
	manager, err := positions.NewPositionManager(managerAddress, client)
	if err != nil {
		return nil, err
	}

	tokenId, err := l.parsePositionID(positionID)
	if err != nil {
		return nil, err
	}

	position, err := manager.Positions(&bind.CallOpts{}, tokenId)
	if err != nil {
		return nil, err
	}

	factoryAddr := common.HexToAddress(uniswapV3FactoryAddr)
	NewFactory, err := factory.NewFactory(factoryAddr, client)
	if err != nil {
		return nil, err
	}

	poolAddr, err := NewFactory.GetPool(&bind.CallOpts{}, position.Token0, position.Token1, position.Fee)
	if err != nil {
		return nil, err
	}

	pool, err := Uniswapv3.NewUniswapv3(poolAddr, client)
	if err != nil {
		return nil, err
	}

	token0Addr, token1Addr, erc20Token0, erc20Token1, err := l.getTokenContracts(client, pool)
	if err != nil {
		return nil, err
	}

	decimals0, err := erc20Token0.Decimals(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	decimals1, err := erc20Token1.Decimals(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	slot0, err := pool.Slot0(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}
	sqrtPriceX96 := slot0.SqrtPriceX96

	rawPrice := MathHelpers.SqrtPriceX96ToPrice(sqrtPriceX96)
	humanPrice := MathHelpers.RawPriceToHuman(rawPrice, decimals0, decimals1)

	leftRangePriceX96, err := MathHelpers.TickToSqrtPriceX96(position.TickLower)
	if err != nil {
		return nil, err
	}
	leftRawPrice := MathHelpers.SqrtPriceX96ToPrice(leftRangePriceX96)
	humanLeftPrice := MathHelpers.RawPriceToHuman(leftRawPrice, decimals0, decimals1)

	rightRangePriceX96, err := MathHelpers.TickToSqrtPriceX96(position.TickUpper)
	if err != nil {
		return nil, err
	}
	rightRawPrice := MathHelpers.SqrtPriceX96ToPrice(rightRangePriceX96)
	humanRightPrice := MathHelpers.RawPriceToHuman(rightRawPrice, decimals0, decimals1)

	amount0, amount1, err := MathHelpers.GetAmountsForLiquidity(sqrtPriceX96, leftRangePriceX96, rightRangePriceX96, position.Liquidity)
	if err != nil {
		return nil, err
	}

	positionInfo := &LPPositionInfo{
		LPAddress:          poolAddr.String(),
		LPFee:              position.Fee.Uint64(),
		Amount0:            amount0,
		Asset0Address:      token0Addr.String(),
		Asset0Decimals:     decimals0,
		Amount1:            amount1,
		Asset1Address:      token1Addr.String(),
		Asset1Decimals:     decimals1,
		CurrentPrice:       humanPrice.String(),
		CurrentPriceX96:    sqrtPriceX96,
		LeftRangePrice:     humanLeftPrice.String(),
		LeftRangePriceX96:  leftRangePriceX96,
		RightRangePrice:    humanRightPrice.String(),
		RightRangePriceX96: rightRangePriceX96,
	}

	c, _ := json.MarshalIndent(positionInfo, "", "  ")
	fmt.Println("positionInfo")
	fmt.Println(string(c))

	return positionInfo, nil
}

func (l *Watcher) GetUnclaimedFees(positionID string) (*TokenAmounts, error) {
	client, err := l.getClient()
	if err != nil {
		return nil, err
	}

	managerAddress := common.HexToAddress(nftPositionManagerAddr)
	manager, err := positions.NewPositionManager(managerAddress, client)
	if err != nil {
		return nil, err
	}

	tokenId, err := l.parsePositionID(positionID)
	if err != nil {
		return nil, err
	}

	position, err := manager.Positions(&bind.CallOpts{}, tokenId)
	if err != nil {
		return nil, err
	}

	factoryAddr := common.HexToAddress(uniswapV3FactoryAddr)
	NewFactory, err := factory.NewFactory(factoryAddr, client)
	if err != nil {
		return nil, err
	}

	poolAddr, err := NewFactory.GetPool(&bind.CallOpts{}, position.Token0, position.Token1, position.Fee)
	if err != nil {
		return nil, err
	}

	pool, err := Uniswapv3.NewUniswapv3(poolAddr, client)
	if err != nil {
		return nil, err
	}

	token0Addr, token1Addr, erc20Token0, erc20Token1, err := l.getTokenContracts(client, pool)
	if err != nil {
		return nil, err
	}

	_ = token0Addr
	_ = token1Addr

	decimals0, err := erc20Token0.Decimals(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}
	decimals1, err := erc20Token1.Decimals(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	feeGrowthGlobal0X128, err := pool.FeeGrowthGlobal0X128(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}
	feeGrowthGlobal1X128, err := pool.FeeGrowthGlobal1X128(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	upperTick, err := pool.Ticks(&bind.CallOpts{}, position.TickUpper)
	if err != nil {
		return nil, err
	}
	lowerTick, err := pool.Ticks(&bind.CallOpts{}, position.TickLower)
	if err != nil {
		return nil, err
	}

	slot0, err := pool.Slot0(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	fees0 := MathHelpers.UnclaimedFeesFromFeeGrowth(
		position.Liquidity,
		slot0.Tick,
		position.TickLower,
		position.TickUpper,
		feeGrowthGlobal0X128,
		lowerTick.FeeGrowthOutside0X128,
		upperTick.FeeGrowthOutside0X128,
		position.FeeGrowthInside0LastX128,
	)
	fees1 := MathHelpers.UnclaimedFeesFromFeeGrowth(
		position.Liquidity,
		slot0.Tick,
		position.TickLower,
		position.TickUpper,
		feeGrowthGlobal1X128,
		lowerTick.FeeGrowthOutside1X128,
		upperTick.FeeGrowthOutside1X128,
		position.FeeGrowthInside1LastX128,
	)

	fmt.Println("uncollected  fees0 is")
	fmt.Println(fees0)
	fmt.Println("uncollected  fees1 is")
	fmt.Println(fees1)

	return &TokenAmounts{
		Amount0:   fees0,
		Decimals0: decimals0,
		Amount1:   fees1,
		Decimals1: decimals1,
	}, nil
}
