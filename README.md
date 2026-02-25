Command build contract Abi cho GO 


abigen --abi=USDT_ERC20_mainnet.json --pkg=usdteth --out=UsdtEth.go --alias _totalSupply=TotalSupplyFunc
abigen --abi=USDT_BEP20_mainnet.json --pkg=usdtbnb --out=UsdtBnb.go --alias _symbol=SymbolFunc,_name=NameFunc,_decimals=DecimalsFunc
abigen --abi=USDT_MATIC_IMPL_mainnet.json --pkg=usdtpol --out=UsdtPol.go 
abigen --abi=USDT_AVAX_IMPL_mainnet.json --pkg=usdtavax --out=UsdtAvax.go 
abigen --abi=USDC_ERC20_IMPL_mainnet.json --pkg=usdceth --out=UsdcEth.go 
abigen --abi=USDC_BEP20_IMPL_mainnet.json --pkg=usdcbnb --out=UsdcBnb.go 
abigen --abi=USDC_MATIC_IMPL_mainnet.json --pkg=usdcpol --out=UsdcPol.go 
abigen --abi=USDC_AVAX_IMPL_mainnet.json --pkg=usdcavax --out=UsdcAvax.go 
