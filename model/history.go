package model

import "time"

type History struct {
	ID         int       `json:"id" gorm:"primary_key;not null"`
	TableName  string    `json:"table_name" gorm:"type:varchar(50);not null"`
	Old        string    `json:"old" gorm:"type:hstore"`
	New        string    `json:"new" gorm:"type:hstore"`
	Operate    string    `json:"operate" gorm:"type:varchar(10);not null"`
	OperatedBy string    `json:"operated_by" gorm:"type:varchar(20);not null"`
	OperatedAt time.Time `json:"operated_at" gorm:"type:timestamp;not null;default:now()"`
	ClientAddr string    `json:"client_addr" gorm:"type:inet;not null"`
	ClientPort int       `json:"client_port" gorm:"type:integer;not null"`
	RequestId  string    `json:"request_id" gorm:"type:char(36);not null"`
}
