/*
Copyright 2026 HAProxy Technologies

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package filterconfig

import (
	"github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/models"
)

// decompression covers decomp-req and decomp-res, which take no parameter and
// are configured with the decompression directives.
type decompression struct{}

func (decompression) Parse(parts []string, _ *models.FilterConfig) error {
	if len(parts) != 0 {
		return errors.ErrInvalidData
	}
	return nil
}

func (decompression) Result(_ models.FilterConfig) string {
	return ""
}
