package i18n

// TopicGroup lists topics whose channels can be matched with one another.
type TopicGroup struct {
	Name   ID
	Topics []ID
}

// TopicGroups returns the registration catalog in display order. The same IDs
// and group membership apply in every language; only the labels are localized.
func TopicGroups() []TopicGroup {
	return []TopicGroup{
		{TopicGroupBusiness, []ID{TopicBusiness, TopicCrypto, TopicMarketing, TopicRealEstate, TopicLaw, TopicFinance}},
		{TopicGroupHome, []ID{TopicHome, TopicFood, TopicAnimals, TopicShopping, TopicFamily}},
		{TopicGroupHealth, []ID{TopicHealth, TopicBeauty, TopicPsychology, TopicSports}},
		{TopicGroupKnowledge, []ID{TopicTech, TopicLanguages, TopicEducation, TopicCareers}},
		{TopicGroupCulture, []ID{TopicArt, TopicBooks, TopicMusic, TopicPhotography, TopicHobbies}},
		{TopicGroupSociety, []ID{TopicNews, TopicCommunity, TopicReligion}},
		{TopicGroupTravel, []ID{TopicTransport, TopicCities, TopicTravel}},
		{TopicGroupEntertainment, []ID{TopicGames, TopicMovies, TopicBlogs, TopicHumor}},
	}
}
