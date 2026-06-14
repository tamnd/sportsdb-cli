package sportsdb

// Team holds flattened team metadata from TheSportsDB.
type Team struct {
	ID          string `json:"id" kit:"id"`
	Name        string `json:"name"`
	Sport       string `json:"sport"`
	League      string `json:"league"`
	Country     string `json:"country"`
	FormedYear  string `json:"formedYear,omitempty"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
}

// Player holds flattened player metadata from TheSportsDB.
type Player struct {
	ID          string `json:"id" kit:"id"`
	Name        string `json:"name"`
	Team        string `json:"team"`
	Nationality string `json:"nationality"`
	BirthDate   string `json:"birthDate,omitempty"`
	Position    string `json:"position"`
	URL         string `json:"url"`
}

// League holds flattened league metadata from TheSportsDB.
type League struct {
	ID         string `json:"id" kit:"id"`
	Name       string `json:"name"`
	Sport      string `json:"sport"`
	Country    string `json:"country"`
	FormedYear string `json:"formedYear,omitempty"`
	URL        string `json:"url"`
}

// Event holds flattened event (match/game) metadata from TheSportsDB.
type Event struct {
	ID        string `json:"id" kit:"id"`
	Name      string `json:"name"`
	HomeTeam  string `json:"homeTeam"`
	AwayTeam  string `json:"awayTeam"`
	Date      string `json:"date"`
	HomeScore string `json:"homeScore,omitempty"`
	AwayScore string `json:"awayScore,omitempty"`
	URL       string `json:"url"`
}

// Sport holds a sport name and ID from TheSportsDB.
type Sport struct {
	ID   string `json:"id" kit:"id"`
	Name string `json:"name"`
}
