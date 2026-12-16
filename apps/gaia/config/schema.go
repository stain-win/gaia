package config

import "reflect"

// This file is the RED-phase skeleton: the exported API Plan 14 consumes, with
// no behaviour yet, so the guard tests compile and fail on their assertions.

// FieldDoc describes one configuration key.
type FieldDoc struct {
	Key, GoType, Type, Default, Doc, Env string
	Flags                                []string
	PerOS, Sensitive                     bool
}

type schemaEntry struct {
	FieldDoc
	index []int
}

// Schema returns every YAML key Config accepts.
func Schema() ([]FieldDoc, error) { return nil, nil }

func schemaFor(_ reflect.Type, _ string) ([]schemaEntry, error) { return nil, nil }

// LegacyKey maps a flat-format key to its current key.
type LegacyKey struct{ Legacy, Current, Note string }

// LegacyKeys lists the flat-format keys.
func LegacyKeys() []LegacyKey { return nil }

// EnvVar describes a GAIA_* variable read outside the config loader.
type EnvVar struct {
	Name, Doc string
	DevOnly   bool
}

// RuntimeEnv lists GAIA_* variables read outside the config loader.
var RuntimeEnv []EnvVar

// Precedence is the override order of configuration layers.
var Precedence []PathSource

// DefaultPaths holds the per-OS default locations.
type DefaultPaths struct{ DBFile, LogFile, CertsDirectory, ConfigFile string }

// DefaultPathsFor returns the per-OS defaults.
func DefaultPathsFor(_, _, _ string) DefaultPaths { return DefaultPaths{} }
