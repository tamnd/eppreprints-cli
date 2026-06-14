package eppreprints

// Paper is a research paper or preprint from Europe PMC.
type Paper struct {
	Rank      int    `json:"rank"`
	Title     string `json:"title"`
	Authors   string `json:"authors"`
	Journal   string `json:"journal"`
	Published string `json:"published"`
	Cited     int    `json:"cited"`
	Open      bool   `json:"open"`
	ID        string `json:"id"`
	URL       string `json:"url"`
}

// wire types

type wireResponse struct {
	HitCount       int            `json:"hitCount"`
	NextCursorMark string         `json:"nextCursorMark"`
	ResultList     wireResultList `json:"resultList"`
}

type wireResultList struct {
	Result []wirePaper `json:"result"`
}

type wirePaper struct {
	ID                   string `json:"id"`
	Source               string `json:"source"`
	PMCID                string `json:"pmcid"`
	Title                string `json:"title"`
	AuthorString         string `json:"authorString"`
	JournalTitle         string `json:"journalTitle"`
	IsOpenAccess         string `json:"isOpenAccess"`
	CitedByCount         int    `json:"citedByCount"`
	FirstPublicationDate string `json:"firstPublicationDate"`
}
