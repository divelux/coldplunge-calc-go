package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

var version = "1.0.0"

const note = "For general education only, not medical advice. Talk to your doctor before cold or heat exposure, " +
	"especially if you have a heart condition, high blood pressure, are pregnant, or have Raynaud's."

const usage = `usage: coldplunge-calc [--metric] {ice,volume,chiller,states} ...

Cold plunge math: ice, tub volume, chiller cost.

  coldplunge-calc ice VOLUME START TARGET [--loss PCT] [--bag SIZE] [--price PER_BAG]
      how much ice to cool the water (gallons, °F, lb; --metric: liters, °C, kg)
  coldplunge-calc volume round|rect|oval --height H --depth D [--diameter D | --length L --width W] [--body WEIGHT]
      tub volume and fill line (inches, lb; --metric: cm, kg)
  coldplunge-calc chiller WATTS HOURS_PER_DAY [--state NAME | --rate CENTS_PER_KWH]
      monthly electricity cost of a chiller (bundled U.S. EIA state rates)
  coldplunge-calc states
      list bundled EIA state rates

  --metric    liters, °C, kg, cm instead of gallons, °F, lb, in
  --version   print the version

Web versions: https://diveluxwellness.com/tools/
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, out, errw io.Writer) int {
	metric := false
	var pos []string
	opts := map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--metric":
			metric = true
		case a == "-h" || a == "--help":
			fmt.Fprint(out, usage)
			return 0
		case a == "--version":
			fmt.Fprintln(out, version)
			return 0
		case strings.HasPrefix(a, "--") && len(a) > 2:
			k, v, ok := strings.Cut(a[2:], "=")
			if !ok {
				if i+1 >= len(args) {
					fmt.Fprintf(errw, "error: --%s needs a value\n", k)
					return 2
				}
				i++
				v = args[i]
			}
			opts[k] = v
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		fmt.Fprint(errw, usage)
		return 2
	}
	num := func(s string) (float64, error) {
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return 0, fmt.Errorf("not a number: %q", s)
		}
		return f, nil
	}
	opt := func(k string, def float64) (float64, error) {
		if v, ok := opts[k]; ok {
			return num(v)
		}
		return def, nil
	}
	fail := func(err error) int { fmt.Fprintln(errw, "error:", err); return 2 }
	allowed := map[string][]string{"ice": {"loss", "bag", "price"}, "volume": {"height", "depth", "diameter", "length", "width", "body"},
		"chiller": {"state", "rate"}, "states": {}}
	keys, ok := allowed[pos[0]]
	if !ok {
		return fail(fmt.Errorf("unknown command %q (ice, volume, chiller, states)", pos[0]))
	}
	for k := range opts {
		found := false
		for _, a := range keys {
			found = found || a == k
		}
		if !found {
			return fail(fmt.Errorf("unknown option --%s for %s", k, pos[0]))
		}
	}
	us := !metric
	switch pos[0] {
	case "ice":
		if len(pos) != 4 {
			return fail(fmt.Errorf("ice needs VOLUME START TARGET"))
		}
		var v [3]float64
		for i := range v {
			f, err := num(pos[i+1])
			if err != nil {
				return fail(err)
			}
			v[i] = f
		}
		loss, err := opt("loss", 20)
		if err != nil {
			return fail(err)
		}
		bag, err := opt("bag", 0)
		if err != nil {
			return fail(err)
		}
		var price *float64
		if _, ok := opts["price"]; ok {
			p, err := opt("price", 0)
			if err != nil {
				return fail(err)
			}
			price = &p
		}
		r, err := IceNeeded(v[0], v[1], v[2], loss/100, bag, price, us)
		if err != nil {
			return fail(err)
		}
		line := fmt.Sprintf("Ice: %.0f %s", r.Ice, r.IceUnit)
		if r.Bags != nil && *r.Bags != 0 {
			line += fmt.Sprintf(" (%d bags)", *r.Bags)
		}
		if r.Cost != nil {
			line += fmt.Sprintf(", $%.2f", *r.Cost)
		}
		fmt.Fprintln(out, line)
		fmt.Fprintf(out, "Heat to remove: %.0f BTU; water rises by %.1f %s\n", r.HeatBTU, r.WaterRise, r.WaterRiseUnit)
		if r.BelowIceLimit {
			fmt.Fprintln(out, "Ice alone can't bring water below about 33°F (0.5°C). Use a chiller for colder water.")
		}
	case "volume":
		if len(pos) != 2 {
			return fail(fmt.Errorf("volume needs a shape: round, rect or oval"))
		}
		if _, ok := opts["height"]; !ok {
			return fail(fmt.Errorf("--height is required"))
		}
		if _, ok := opts["depth"]; !ok {
			return fail(fmt.Errorf("--depth is required"))
		}
		var f [6]float64
		for i, k := range []string{"height", "depth", "diameter", "length", "width", "body"} {
			x, err := opt(k, 0)
			if err != nil {
				return fail(err)
			}
			f[i] = x
		}
		r, err := TubVolume(pos[1], f[0], f[1], f[2], f[3], f[4], f[5], us)
		if err != nil {
			return fail(err)
		}
		fmt.Fprintf(out, "Fill with %.0f %s (to %.1f %s); brim %.0f %s\n", r.Fill, r.VolumeUnit, r.FillDepth, r.LengthUnit, r.Brim, r.VolumeUnit)
		fmt.Fprintf(out, "Water weight %.0f %s; floor load %.0f %s\n", r.WaterWeight, r.WeightUnit, r.FloorLoad, r.LoadUnit)
	case "chiller":
		if len(pos) != 3 {
			return fail(fmt.Errorf("chiller needs WATTS HOURS_PER_DAY"))
		}
		w, err := num(pos[1])
		if err != nil {
			return fail(err)
		}
		h, err := num(pos[2])
		if err != nil {
			return fail(err)
		}
		var cents *float64
		if _, ok := opts["rate"]; ok {
			c, err := opt("rate", 0)
			if err != nil {
				return fail(err)
			}
			cents = &c
		}
		r, err := ChillerCost(w, h, opts["state"], cents)
		if err != nil {
			return fail(err)
		}
		fmt.Fprintf(out, "%.2f kWh/day, %.0f kWh/month at %.2f¢/kWh\n", r.KWhDay, r.KWhMonth, r.CentsPerKWh)
		fmt.Fprintf(out, "$%.2f per month, $%.2f per year\n", r.CostMonth, r.CostYear)
	case "states":
		rt := StateRates()
		for _, k := range rt.Names {
			fmt.Fprintf(out, "%-22s %6.2f\n", k, rt.Cents[k])
		}
		fmt.Fprintf(out, "%-22s %6.2f   (%s)\n", "U.S. average", rt.USAverage, rt.Source)
	}
	fmt.Fprintln(out, note)
	return 0
}
