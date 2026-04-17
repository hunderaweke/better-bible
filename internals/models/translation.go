package models

type TextDirection string

const (
	TextDirectionLTR TextDirection = "ltr"
	TextDirectionRTL TextDirection = "rtl"
)

type TranslationFormat string

const (
	TranslationFormatJSON TranslationFormat = "json"
	TranslationFormatUSFM TranslationFormat = "usfm"
)

type AvailableTranslations struct {
	Translations []Translation `json:"translations"`
}

type Translation struct {
	ID                              string              `json:"id"`
	Name                            string              `json:"name"`
	EnglishName                     string              `json:"englishName"`
	Website                         string              `json:"website"`
	LicenseURL                      string              `json:"licenseUrl"`
	ShortName                       string              `json:"shortName"`
	Language                        string              `json:"language"`
	LanguageName                    *string             `json:"languageName,omitempty"`
	LanguageEnglishName             *string             `json:"languageEnglishName,omitempty"`
	TextDirection                   TextDirection       `json:"textDirection"`
	AvailableFormats                []TranslationFormat `json:"availableFormats"`
	ListOfBooksAPILink              string              `json:"listOfBooksApiLink"`
	NumberOfBooks                   int                 `json:"numberOfBooks"`
	TotalNumberOfChapters           int                 `json:"totalNumberOfChapters"`
	TotalNumberOfVerses             int                 `json:"totalNumberOfVerses"`
	NumberOfApocryphalBooks         *int                `json:"numberOfApocryphalBooks,omitempty"`
	TotalNumberOfApocryphalChapters *int                `json:"totalNumberOfApocryphalChapters,omitempty"`
	TotalNumberOfApocryphalVerses   *int                `json:"totalNumberOfApocryphalVerses,omitempty"`
}
