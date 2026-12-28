package pages

import "github.com/flamendless/ggbc/web/templates"

func PublicFooterData(churchName, scheduleLine string, settings SiteSettingsView, ministryNames []string, showAdminLink, suppressPreFooterGap bool) templates.PublicFooterData {
	return templates.PublicFooterData{
		ChurchName:           churchName,
		Address:              settings.ChurchAddress,
		MapsURL:              settings.MapsHref(),
		ScheduleLine:         scheduleLine,
		MinistryNames:        ministryNames,
		Social:               settings.ToSocialLinks(),
		ShowAdminLink:        showAdminLink,
		SuppressPreFooterGap: suppressPreFooterGap,
	}
}