# coldplunge-calc (Go)

One small portable executable for three questions people ask when they set up a cold plunge or ice bath at home. No installer, no network access, no dependencies.

| command | answers |
|---|---|
| `coldplunge-calc ice 100 70 50 --bag 10` | How many pounds of ice cool 100 gallons from 70 °F to 50 °F, in 10 lb bags |
| `coldplunge-calc volume round --diameter 32 --height 30 --depth 26 --body 180` | How much water to pour so it reaches your shoulders once you sit in, the water weight and the floor load |
| `coldplunge-calc chiller 500 8 --state California` | What a 500 W chiller running 8 hours a day costs per month at the average residential price in your state |
| `coldplunge-calc states` | The bundled U.S. EIA residential electricity prices (all 50 states and DC) |

Add `--metric` for liters, °C, kg and cm.

```
> coldplunge-calc ice 100 70 50 --bag 10 --price 2.99
Ice: 121 lb (13 bags), $38.87
Heat to remove: 19996 BTU; water rises by 14.5 gal
```

## How it works

- **Ice.** An energy balance. The heat taken out of the water (mass × 4.18 kJ/kg·°C × temperature drop, plus a 20 % allowance for heat from the tub, the air and you, `--loss` to change it) equals what the ice absorbs: warming from freezer temperature (25 °F) to 0 °C, melting (333.55 kJ/kg), and the meltwater warming to the target. Ice alone cannot take water much below 33 °F; for colder water you need a chiller.
- **Volume.** Area × height for round, rectangular and oval tubs. Your body displaces about 0.9 × its weight in water, so the tool subtracts that from the water you pour.
- **Chiller cost.** watts × hours ÷ 1000 × 30.4 days × ¢/kWh ÷ 100. Rates: U.S. Energy Information Administration, Electric Power Monthly, Table 5.6.A (residential average price, September 2026, preliminary). Use `--rate` with the price on your own bill.

This is a Go port of the Python package [coldplunge-calc](https://github.com/divelux/coldplunge-calc). `go test` runs the CLI against the Python original on 6,000 random inputs and requires identical output. The same calculators run in the browser at [diveluxwellness.com/tools](https://diveluxwellness.com/tools/), made by DIVELUX Wellness in Irvine, California.

## Safety

For general education only, not medical advice. Talk to your doctor before cold or heat exposure, especially if you have a heart condition, high blood pressure, are pregnant, or have Raynaud's. Start with short sessions, keep your head above water, and don't plunge alone the first times or after drinking alcohol. Plug a chiller only into a GFCI-protected outlet, without an extension cord, and follow its manual.

## Build

```
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=1.0.0" -o coldplunge-calc.exe .
```

Windows users can also install it with Chocolatey: `choco install coldplunge-calc` (folder `choco/`).

## License

MIT, © 2026 DIVELUX Inc.
