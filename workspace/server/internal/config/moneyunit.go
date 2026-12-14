package config

import (
	"errors"
	"fmt"
	"math"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// ErrMoneyUnit reports a worker config whose solver.money_unit_vnd is missing or unusable.
var ErrMoneyUnit = errors.New("worker config has no usable solver.money_unit_vnd")

// MoneyUnitVND reads `solver.money_unit_vnd` from the Rust worker's config.yaml. It is the
// one place that value comes from: the worker solves with it, the seed converts fees with
// it, and the instance builder multiplies budgets with it, so the operator edits one key.
func MoneyUnitVND(path string) (int64, error) {
	k, err := readWorkerConfig(path)
	if err != nil {
		return 0, err
	}
	if !k.Exists("solver.money_unit_vnd") {
		return 0, fmt.Errorf("%w: %s", ErrMoneyUnit, path)
	}
	// Int64 would truncate 1.5 to 1; the money unit is a whole number of đồng or nothing.
	unit := k.Float64("solver.money_unit_vnd")
	if unit < 1 || unit != math.Trunc(unit) || unit > math.MaxInt64 {
		return 0, fmt.Errorf("%w: %s", ErrMoneyUnit, path)
	}
	return int64(unit), nil
}

// MinDiversity reads the F9 floor shared by Gin's instance builder and the worker.
func MinDiversity(path string) (float64, error) {
	k, err := readWorkerConfig(path)
	if err != nil {
		return 0, err
	}
	if !k.Exists("solver.min_diversity") {
		return 0, fmt.Errorf("worker config has no usable solver.min_diversity: %s", path)
	}
	diversity := k.Float64("solver.min_diversity")
	if math.IsNaN(diversity) || math.IsInf(diversity, 0) || diversity < 0 || diversity > 1 {
		return 0, fmt.Errorf("worker config has no usable solver.min_diversity: %s", path)
	}
	return diversity, nil
}

func readWorkerConfig(path string) (*koanf.Koanf, error) {
	k := koanf.New(".")
	if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("read worker config: %w", err)
	}
	return k, nil
}
