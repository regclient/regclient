// Copyright the regclient contributors.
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

package reproducible

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestTimeNow(t *testing.T) {
	t.Run("NoEnv", func(t *testing.T) {
		t.Setenv(EpocEnv, "")
		t.Setenv(legacyEpocEnv, "")
		curTimeNow := TimeNow()
		if curTimeNow.After(time.Now()) {
			t.Error("timeNow reported a time after OS time now")
		}
	})
	t.Run("WithEnv", func(t *testing.T) {
		timePrev := time.Now().Add(-1 * time.Hour).Round(time.Second)
		timeSec := fmt.Sprintf("%d", timePrev.Unix())
		t.Setenv(EpocEnv, timeSec)
		t.Setenv(legacyEpocEnv, "")
		curTimeNow := TimeNow()
		if !curTimeNow.Equal(timePrev) {
			t.Errorf("timeNow did not use the epoc, expected %d, received %d", timePrev.Unix(), curTimeNow.Unix())
		}
	})
	t.Run("LegacyEnv", func(t *testing.T) {
		timePrev := time.Now().Add(-1 * time.Hour).Round(time.Second)
		timeSec := fmt.Sprintf("%d", timePrev.Unix())
		t.Setenv(EpocEnv, "")
		t.Setenv(legacyEpocEnv, timeSec)
		curTimeNow := TimeNow()
		if !curTimeNow.Equal(timePrev) {
			t.Errorf("timeNow did not use the legacy epoc, expected %d, received %d", timePrev.Unix(), curTimeNow.Unix())
		}
	})
}

func TestTimeEpocEnv(t *testing.T) {
	timeNow := time.Now().Add(-1 * time.Hour).Round(time.Second)
	timeSec := fmt.Sprintf("%d", timeNow.Unix())
	timeOther := timeNow.Add(-1 * time.Hour)
	t.Run("StandardPrecedesLegacy", func(t *testing.T) {
		t.Setenv(EpocEnv, timeSec)
		t.Setenv(legacyEpocEnv, fmt.Sprintf("%d", timeOther.Unix()))
		got, err := TimeEpocEnv()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !got.Equal(timeNow) {
			t.Errorf("expected %d, received %d", timeNow.Unix(), got.Unix())
		}
	})
	t.Run("InvalidStandard", func(t *testing.T) {
		t.Setenv(EpocEnv, "invalid")
		t.Setenv(legacyEpocEnv, timeSec)
		if _, err := TimeEpocEnv(); err == nil {
			t.Error("expected an error for an invalid standard variable")
		}
	})
	t.Run("Unset", func(t *testing.T) {
		t.Setenv(EpocEnv, "")
		t.Setenv(legacyEpocEnv, "")
		if _, err := TimeEpocEnv(); !errors.Is(err, errInvalidEpoc) {
			t.Errorf("expected errInvalidEpoc, received %v", err)
		}
	})
}
