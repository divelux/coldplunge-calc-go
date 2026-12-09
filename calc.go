// Package main: coldplunge-calc, cold plunge math in one portable executable.
// A port of the Python package coldplunge-calc 1.0.0 (same formulas as the free
// web calculators at https://diveluxwellness.com/tools/). MIT License, (c) 2026 DIVELUX Inc.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

const (
	galL      = 3.785411784 // liters per US gallon
	lbKg      = 0.45359237  // kg per pound
	in3PerGal = 231.0       // cubic inches per US gallon
	lbPerGal  = 8.345       // pounds of water per US gallon (approx.)
	cWater    = 4.18        // kJ/kg/°C, liquid water
	cIce      = 2.05        // kJ/kg/°C, ice
	lFusion   = 333.55      // kJ/kg, latent heat of melting ice
	kjPerBtu  = 1.05506
)

func fToC(f float64) float64 { return (f - 32.0) * 5.0 / 9.0 }

type IceResult struct {
	Ice           float64  `json:"ice"`
	IceUnit       string   `json:"ice_unit"`
	HeatKJ        float64  `json:"heat_kj"`
	HeatBTU       float64  `json:"heat_btu"`
	WaterRise     float64  `json:"water_rise"`
	WaterRiseUnit string   `json:"water_rise_unit"`
	BelowIceLimit bool     `json:"below_ice_limit"`
	Bags          *int     `json:"bags"`
	Cost          *float64 `json:"cost"`
}

// IceNeeded: ice to cool volume of water from start to target (US: gal, °F, lb; metric: L, °C, kg).
// loss is the heat-gain allowance (0.20 = 20 %); store ice is taken at 25 °F.
func IceNeeded(volume, start, target, loss, bag float64, price *float64, us bool) (IceResult, error) {
	var r IceResult
	if !(volume > 0) {
		return r, errors.New("volume must be positive")
	}
	t1, t2 := start, target
	if us {
		t1, t2 = fToC(start), fToC(target)
	}
	ti := math.Min(fToC(25.0), 0)
	if t2 >= t1 {
		return r, errors.New("target must be colder than the starting water")
	}
	kgWater := volume
	if us {
		kgWater = volume * galL
	}
	q := kgWater * cWater * (t1 - t2) * (1 + math.Max(0, loss))
	perKg := cIce*(0-ti) + lFusion + cWater*math.Max(t2, 0)
	iceKg := q / perKg
	r.Ice, r.IceUnit, r.WaterRise, r.WaterRiseUnit = iceKg, "kg", iceKg, "L"
	if us {
		r.Ice, r.IceUnit, r.WaterRise, r.WaterRiseUnit = iceKg/lbKg, "lb", iceKg/galL, "gal"
	}
	r.HeatKJ, r.HeatBTU, r.BelowIceLimit = q, q/kjPerBtu, t2 <= 0.5
	if bag > 0 {
		b := int(math.Ceil(r.Ice / bag))
		r.Bags = &b
		if price != nil && *price >= 0 {
			c := math.Round(float64(b)**price*100) / 100
			r.Cost = &c
		}
	}
	return r, nil
}

type TubResult struct {
	Brim, Fill, FillDepth, Displaced, WaterWeight, FloorLoad float64
	VolumeUnit, LengthUnit, WeightUnit, LoadUnit             string
	Overflow                                                 bool
}

// TubVolume: round (diameter), rect (length x width) or oval tub. US: in, lb, gal; metric: cm, kg, L.
// waterDepth is the depth wanted while sitting in it; a body displaces about 0.9 x its weight.
func TubVolume(shape string, height, waterDepth, diameter, length, width, body float64, us bool) (TubResult, error) {
	var r TubResult
	var area float64
	switch shape {
	case "round":
		area = math.Pi * diameter * diameter / 4
	case "rect":
		area = length * width
	case "oval":
		area = math.Pi * length * width / 4
	default:
		return r, errors.New("shape must be 'round', 'rect' or 'oval'")
	}
	if !(area > 0 && height > 0 && waterDepth > 0) {
		return r, errors.New("dimensions must be positive")
	}
	div := 1000.0
	if us {
		div = in3PerGal
	}
	r.Brim, r.Fill = area*height/div, area*waterDepth/div
	r.Displaced = 0.9 * body
	if us {
		r.Displaced = 0.9 * body / lbPerGal
	}
	r.Fill -= r.Displaced
	if r.Fill <= 0 {
		return r, errors.New("water depth is too low for this body weight")
	}
	r.FillDepth = r.Fill * div / area
	r.WaterWeight = r.Fill
	foot := area / 10000.0
	r.VolumeUnit, r.LengthUnit, r.WeightUnit, r.LoadUnit = "L", "cm", "kg", "kg/m2"
	if us {
		r.WaterWeight, foot = r.Fill*lbPerGal, area/144.0
		r.VolumeUnit, r.LengthUnit, r.WeightUnit, r.LoadUnit = "gal", "in", "lb", "lb/ft2"
	}
	r.FloorLoad = (r.WaterWeight + body) / foot
	r.Overflow = waterDepth > height
	return r, nil
}

//go:embed rates.json
var ratesJSON []byte

type Rates struct {
	Source    string
	USAverage float64
	Names     []string // in file order
	Cents     map[string]float64
}

// StateRates: U.S. EIA residential average electricity price by state, cents per kWh (bundled snapshot).
func StateRates() Rates {
	var raw struct {
		Source    string          `json:"source"`
		USAverage float64         `json:"us_average"`
		States    json.RawMessage `json:"states"`
	}
	if err := json.Unmarshal(ratesJSON, &raw); err != nil {
		panic(err)
	}
	r := Rates{Source: raw.Source, USAverage: raw.USAverage, Cents: map[string]float64{}}
	dec := json.NewDecoder(bytes.NewReader(raw.States))
	dec.Token()
	for dec.More() {
		k, _ := dec.Token()
		var v float64
		dec.Decode(&v)
		r.Names = append(r.Names, k.(string))
		r.Cents[k.(string)] = v
	}
	return r
}

type ChillerResult struct{ KWhDay, KWhMonth, CostMonth, CostYear, CentsPerKWh float64 }

// ChillerCost: watts x hours / 1000 x days x cents/kWh / 100 (30.4 days a month).
func ChillerCost(watts, hours float64, state string, cents *float64) (ChillerResult, error) {
	var r ChillerResult
	if !(watts > 0) || !(hours >= 0 && hours <= 24) {
		return r, errors.New("watts must be positive and hours between 0 and 24")
	}
	var c float64
	if cents != nil {
		c = *cents
	} else {
		rt := StateRates()
		c = rt.USAverage
		if state != "" {
			v, ok := rt.Cents[state]
			if !ok {
				return r, fmt.Errorf("unknown state %q (see: coldplunge-calc states)", state)
			}
			c = v
		}
	}
	r.KWhDay = watts * hours / 1000.0
	r.KWhMonth = r.KWhDay * 30.4
	r.CostMonth = r.KWhDay * 30.4 * c / 100.0
	r.CostYear = r.KWhDay * 365 * c / 100.0
	r.CentsPerKWh = c
	return r, nil
}
