package model

import (
	"encoding/json"

	jwt "github.com/dgrijalva/jwt-go"
	"gopkg.in/go-playground/validator.v9"
)

var (
	SECRET = "wIiwibWFjIjoiMDA6NTA6NTY6YjA6Yjk6ODQiLCJ0eXBlIjoxLCJ3YXJyYW50eSIMSwiYXV0aCI6eyJuZXR3b3JrIjoxMCwic2VydmVyIjoxMCwiZGF0YWJhc"
)

type License struct {
	License  string           `json:"license" gorm:"type:text;not null;default:''" binding:"required"`
	Customer string           `json:"customer" gorm:"-"`
	Products []LicenseProduct `json:"products" gorm:"-"`
}

type LicenseProduct struct {
	Code       string      `json:"code" gorm:"type:varchar(15);not null;default:''"`
	Name       string      `json:"name" gorm:"type:varchar(20);not null;default:''"`
	SN         string      `json:"sn" gorm:"type:varchar(100);not null;default:''"`
	Version    string      `json:"version" gorm:"type:varchar(20);not null;default:''"`
	Type       string      `json:"type" gorm:"type:varchar(8);not null;default:'trial'" validate:"oneof=trial official"`
	Activation string      `json:"activation" gorm:"type:date;not null;default:''"`
	Expiration string      `json:"expiration" gorm:"type:date;not null;default:''"`
	Warranty   string      `json:"warranty" gorm:"type:date;not null;default:'2006-01-02'"`
	Pricing    pricingInfo `json:"pricing" gorm:"type:jsonb;not null;default:'{}'"`
}

// Validate the fields.
func (m *License) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

type IdentCard struct {
	Customer string        `json:"customer" validate:"required"`
	MAC      string        `json:"MAC" validate:"required"`
	IP       string        `json:"ip" validate:"required"`
	Products []productInfo `json:"products" validate:"required"`
}

type productInfo struct {
	Code     string      `json:"code" validate:"required"`
	Name     string      `json:"name" validate:"required"`
	Type     string      `json:"type" validate:"required,oneof=trial official"`
	Month    int8        `json:"month"`
	Warranty string      `json:"warranty"`
	Pricing  pricingInfo `json:"pricing" validate:"required"`
}

type pricingInfo struct {
	Type     string `json:"type" validate:"required,oneof=set node"`
	Quantity int    `json:"quantity"`
	Remain   int    `json:"remain"`
}

// Validate the fields.
func (m *IdentCard) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

// Generate trial license
/* func (m *License) GenTrialLicense() (err error) {
	var ic IdentCard
	_ = json.Unmarshal(decoded, &ic)

	var exp string = ""
	var war string = ""
	switch ic.Type {
	case "trial":
		hour := int(ic.Month) * 30 * 24
		exp = time.Now().Add(time.Duration(hour) * time.Hour).Format("2006-01-02")
		break
	case "official":
		war = ic.Warranty
		break
	default:
		break
	}

	// 计价模式
	var pricing = make(map[string]interface{})
	pricing["type"] = "node"
	pricing["amount"] = 100
	prb, _ := json.Marshal(pricing)

	var pds = make([]mapClaim, 0)
	var clm = mapClaim{
		"code":       lp.Code,
		"name":       lp.Name,
		"sn":         "",
		"type":       lp.Type,
		"version":    VERSON,
		"activation": lp.Activation,
		"expiration": lp.Expiration,
		"warranty":   "",
		"pricing":    prb,
	}
	pds = append(pds, clm)

	license := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"customer": "试用版",
		"products": pds,
	})

	m.Customer = ic.Customer
	// Sign the license with the specified secret.
	m.License, err = license.SignedString([]byte(SECRET))

	return
}
*/

// Parse license
func (m *License) Parse() (err error) {
	// Parse the license.
	license, err := jwt.Parse(m.License, secretFunc(SECRET))

	// Parse error.
	if err != nil {
		return

		// Read the license if it's valid.
	} else if claims, ok := license.Claims.(jwt.MapClaims); ok && license.Valid {
		prds := claims["products"].([]interface{})
		b, err := json.Marshal(prds)
		if err != nil {
			return err
		}

		var lps []LicenseProduct
		err = json.Unmarshal(b, &lps)
		if err != nil {
			return err
		}

		m.Products = lps
		m.Customer = claims["customer"].(string)

		return nil

		// Other errors.
	} else {
		return
	}
}

type mapClaim map[string]interface{}

// secretFunc validates the secret format.
func secretFunc(secret string) jwt.Keyfunc {
	return func(token *jwt.Token) (interface{}, error) {
		// Make sure the `alg` is what we except.
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}

		return []byte(secret), nil
	}
}
