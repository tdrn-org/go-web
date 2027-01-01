//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package i18n

import (
	"reflect"

	"github.com/tdrn-org/go-conf"
	"golang.org/x/text/language"
)

// Init sets the supported locales for this application.
// The first locale is used as the default locale.
func Init(locales []language.Tag) {
	conf.LookupServiceOrDefault[I18NService](nil).Init(locales)
}

// GetSupportedLocales gets the supported locales for this application, as
// set via [Init].
func GetSupportedLocales() []language.Tag {
	return conf.LookupServiceOrDefault[I18NService](nil).GetSupportedLocales()
}

// I18NService defines the [conf.Service] for I18N related configurations.
type I18NService interface {
	conf.Service
	Init(locales []language.Tag)
	GetSupportedLocales() []language.Tag
}

type supportedLocalesService struct {
	supportedLocales []language.Tag
}

func (*supportedLocalesService) Type() reflect.Type {
	return reflect.TypeFor[I18NService]()
}

func (s *supportedLocalesService) Init(locales []language.Tag) {
	s.supportedLocales = locales
}
func (s *supportedLocalesService) GetSupportedLocales() []language.Tag {
	if len(s.supportedLocales) == 0 {
		return []language.Tag{language.English}
	}
	return s.supportedLocales
}

func init() {
	_ = conf.BindService[I18NService](&supportedLocalesService{})
}
