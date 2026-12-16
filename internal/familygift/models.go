package familygift

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	PhotoURL string `json:"photoUrl"`
}

type House struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	PictureURL string `json:"pictureUrl"`
	Users      []User `json:"users"`
}

type Gift struct {
	Category               any     `json:"category"`
	ListHouseVisible       []House `json:"listHouseVisible"`
	ID                     int64   `json:"id"`
	Name                   string  `json:"name"`
	Price                  float64 `json:"price"`
	PhotoURL               string  `json:"photoUrl"`
	GiftURL                string  `json:"giftUrl"`
	AffiliatedURL          string  `json:"affiliatedUrl"`
	GiftComment            string  `json:"giftComment"`
	Rate                   *int    `json:"rate"`
	Owner                  User    `json:"owner"`
	CanBeTakenMultipleTime bool    `json:"canBeTakenMultipleTime"`
}

type Product struct {
	Name          string `json:"name"`
	Price         string `json:"price"`
	ImageURL      string `json:"imageUrl"`
	URL           string `json:"url"`
	AffiliatedURL string `json:"affiliatedUrl"`
	IsEmpty       bool   `json:"isEmpty"`
}
