// Code generated with struct_equal_generator; DO NOT EDIT.

// Copyright 2019 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

//go:build equal

package models

import (
	"encoding/json"
	"testing"

	"github.com/go-faker/faker/v4"
	"github.com/go-faker/faker/v4/pkg/options"

	jsoniter "github.com/json-iterator/go"
)

func TestTuneQuicOptionsEqual(t *testing.T) {
	samples := []struct {
		a, b TuneQuicOptions
	}{}
	for i := 0; i < 2; i++ {
		var sample TuneQuicOptions
		var result TuneQuicOptions
		err := faker.FakeData(&sample, options.WithIgnoreInterface(true))
		if err != nil {
			t.Error(err)
		}
		byteJSON, err := json.Marshal(sample)
		if err != nil {
			t.Error(err)
		}
		err = json.Unmarshal(byteJSON, &result)
		if err != nil {
			t.Error(err)
		}

		samples = append(samples, struct {
			a, b TuneQuicOptions
		}{sample, result})
	}

	for _, sample := range samples {
		result := sample.a.Equal(sample.b)
		if !result {
			json := jsoniter.ConfigCompatibleWithStandardLibrary
			a, err := json.Marshal(&sample.a)
			if err != nil {
				t.Error(err)
			}
			b, err := json.Marshal(&sample.b)
			if err != nil {
				t.Error(err)
			}
			t.Errorf("Expected TuneQuicOptions to be equal, but it is not %s %s", a, b)
		}
	}
}

func TestTuneQuicOptionsEqualFalse(t *testing.T) {
	samples := []struct {
		a, b TuneQuicOptions
	}{}
	for i := 0; i < 2; i++ {
		var sample TuneQuicOptions
		var result TuneQuicOptions
		// Non-empty slices and maps: if both sides got an empty one, that
		// field would compare equal and the diff field count would be short.
		err := faker.FakeData(&sample, options.WithIgnoreInterface(true), options.WithRandomMapAndSliceMinSize(1))
		if err != nil {
			t.Error(err)
		}
		err = faker.FakeData(&result, options.WithIgnoreInterface(true), options.WithRandomMapAndSliceMinSize(1))
		if err != nil {
			t.Error(err)
		}
		result.BeCcCubicMinLosses = Ptr(*sample.BeCcCubicMinLosses + 1)
		result.BeCcMaxFrameLoss = Ptr(*sample.BeCcMaxFrameLoss + 1)
		result.BeCcMaxWinSize = Ptr(*sample.BeCcMaxWinSize + 1)
		result.BeCcReorderRatio = Ptr(*sample.BeCcReorderRatio + 1)
		result.BeMaxIdleTimeout = Ptr(*sample.BeMaxIdleTimeout + 1)
		result.BeSecGlitchesThreshold = Ptr(*sample.BeSecGlitchesThreshold + 1)
		result.BeStreamDataRatio = Ptr(*sample.BeStreamDataRatio + 1)
		result.BeStreamMaxConcurrent = Ptr(*sample.BeStreamMaxConcurrent + 1)
		result.BeStreamRxbuf = Ptr(*sample.BeStreamRxbuf + 1)
		result.FeCcCubicMinLosses = Ptr(*sample.FeCcCubicMinLosses + 1)
		result.FeCcMaxFrameLoss = Ptr(*sample.FeCcMaxFrameLoss + 1)
		result.FeCcMaxWinSize = Ptr(*sample.FeCcMaxWinSize + 1)
		result.FeCcReorderRatio = Ptr(*sample.FeCcReorderRatio + 1)
		result.FeMaxIdleTimeout = Ptr(*sample.FeMaxIdleTimeout + 1)
		result.FeSecGlitchesThreshold = Ptr(*sample.FeSecGlitchesThreshold + 1)
		result.FeSecRetryThreshold = Ptr(*sample.FeSecRetryThreshold + 1)
		result.FeStreamDataRatio = Ptr(*sample.FeStreamDataRatio + 1)
		result.FeStreamMaxConcurrent = Ptr(*sample.FeStreamMaxConcurrent + 1)
		result.FeStreamRxbuf = Ptr(*sample.FeStreamRxbuf + 1)
		result.FrontendMaxIdleTimeout = Ptr(*sample.FrontendMaxIdleTimeout + 1)
		result.FrontendMaxStreamsBidi = Ptr(*sample.FrontendMaxStreamsBidi + 1)
		result.FrontendMaxTxMemory = Ptr(*sample.FrontendMaxTxMemory + 1)
		result.FrontendStreamMaxTotal = Ptr(*sample.FrontendStreamMaxTotal + 1)
		result.MaxFrameLoss = Ptr(*sample.MaxFrameLoss + 1)
		result.MemTxMax = Ptr(*sample.MemTxMax + 1)
		result.ReorderRatio = Ptr(*sample.ReorderRatio + 1)
		result.RetryThreshold = Ptr(*sample.RetryThreshold + 1)
		result.SecStatelessResetRate = Ptr(*sample.SecStatelessResetRate + 1)
		samples = append(samples, struct {
			a, b TuneQuicOptions
		}{sample, result})
	}

	for _, sample := range samples {
		result := sample.a.Equal(sample.b)
		if result {
			json := jsoniter.ConfigCompatibleWithStandardLibrary
			a, err := json.Marshal(&sample.a)
			if err != nil {
				t.Error(err)
			}
			b, err := json.Marshal(&sample.b)
			if err != nil {
				t.Error(err)
			}
			t.Errorf("Expected TuneQuicOptions to be different, but it is not %s %s", a, b)
		}
	}
}

func TestTuneQuicOptionsDiff(t *testing.T) {
	samples := []struct {
		a, b TuneQuicOptions
	}{}
	for i := 0; i < 2; i++ {
		var sample TuneQuicOptions
		var result TuneQuicOptions
		err := faker.FakeData(&sample, options.WithIgnoreInterface(true))
		if err != nil {
			t.Error(err)
		}
		byteJSON, err := json.Marshal(sample)
		if err != nil {
			t.Error(err)
		}
		err = json.Unmarshal(byteJSON, &result)
		if err != nil {
			t.Error(err)
		}

		samples = append(samples, struct {
			a, b TuneQuicOptions
		}{sample, result})
	}

	for _, sample := range samples {
		result := sample.a.Diff(sample.b)
		if len(result) != 0 {
			json := jsoniter.ConfigCompatibleWithStandardLibrary
			a, err := json.Marshal(&sample.a)
			if err != nil {
				t.Error(err)
			}
			b, err := json.Marshal(&sample.b)
			if err != nil {
				t.Error(err)
			}
			t.Errorf("Expected TuneQuicOptions to be equal, but it is not %s %s, %v", a, b, result)
		}
	}
}

func TestTuneQuicOptionsDiffFalse(t *testing.T) {
	samples := []struct {
		a, b TuneQuicOptions
	}{}
	for i := 0; i < 2; i++ {
		var sample TuneQuicOptions
		var result TuneQuicOptions
		// Non-empty slices and maps: if both sides got an empty one, that
		// field would compare equal and the diff field count would be short.
		err := faker.FakeData(&sample, options.WithIgnoreInterface(true), options.WithRandomMapAndSliceMinSize(1))
		if err != nil {
			t.Error(err)
		}
		err = faker.FakeData(&result, options.WithIgnoreInterface(true), options.WithRandomMapAndSliceMinSize(1))
		if err != nil {
			t.Error(err)
		}
		result.BeCcCubicMinLosses = Ptr(*sample.BeCcCubicMinLosses + 1)
		result.BeCcMaxFrameLoss = Ptr(*sample.BeCcMaxFrameLoss + 1)
		result.BeCcMaxWinSize = Ptr(*sample.BeCcMaxWinSize + 1)
		result.BeCcReorderRatio = Ptr(*sample.BeCcReorderRatio + 1)
		result.BeMaxIdleTimeout = Ptr(*sample.BeMaxIdleTimeout + 1)
		result.BeSecGlitchesThreshold = Ptr(*sample.BeSecGlitchesThreshold + 1)
		result.BeStreamDataRatio = Ptr(*sample.BeStreamDataRatio + 1)
		result.BeStreamMaxConcurrent = Ptr(*sample.BeStreamMaxConcurrent + 1)
		result.BeStreamRxbuf = Ptr(*sample.BeStreamRxbuf + 1)
		result.FeCcCubicMinLosses = Ptr(*sample.FeCcCubicMinLosses + 1)
		result.FeCcMaxFrameLoss = Ptr(*sample.FeCcMaxFrameLoss + 1)
		result.FeCcMaxWinSize = Ptr(*sample.FeCcMaxWinSize + 1)
		result.FeCcReorderRatio = Ptr(*sample.FeCcReorderRatio + 1)
		result.FeMaxIdleTimeout = Ptr(*sample.FeMaxIdleTimeout + 1)
		result.FeSecGlitchesThreshold = Ptr(*sample.FeSecGlitchesThreshold + 1)
		result.FeSecRetryThreshold = Ptr(*sample.FeSecRetryThreshold + 1)
		result.FeStreamDataRatio = Ptr(*sample.FeStreamDataRatio + 1)
		result.FeStreamMaxConcurrent = Ptr(*sample.FeStreamMaxConcurrent + 1)
		result.FeStreamRxbuf = Ptr(*sample.FeStreamRxbuf + 1)
		result.FrontendMaxIdleTimeout = Ptr(*sample.FrontendMaxIdleTimeout + 1)
		result.FrontendMaxStreamsBidi = Ptr(*sample.FrontendMaxStreamsBidi + 1)
		result.FrontendMaxTxMemory = Ptr(*sample.FrontendMaxTxMemory + 1)
		result.FrontendStreamMaxTotal = Ptr(*sample.FrontendStreamMaxTotal + 1)
		result.MaxFrameLoss = Ptr(*sample.MaxFrameLoss + 1)
		result.MemTxMax = Ptr(*sample.MemTxMax + 1)
		result.ReorderRatio = Ptr(*sample.ReorderRatio + 1)
		result.RetryThreshold = Ptr(*sample.RetryThreshold + 1)
		result.SecStatelessResetRate = Ptr(*sample.SecStatelessResetRate + 1)
		samples = append(samples, struct {
			a, b TuneQuicOptions
		}{sample, result})
	}

	for _, sample := range samples {
		result := sample.a.Diff(sample.b)
		listDiffFields := GetListOfDiffFields(result)
		if len(listDiffFields) != 38 {
			json := jsoniter.ConfigCompatibleWithStandardLibrary
			a, err := json.Marshal(&sample.a)
			if err != nil {
				t.Error(err)
			}
			b, err := json.Marshal(&sample.b)
			if err != nil {
				t.Error(err)
			}
			t.Errorf("Expected TuneQuicOptions to be different in 38 cases, but it is not (%d) %s %s", len(listDiffFields), a, b)
		}
	}
}
