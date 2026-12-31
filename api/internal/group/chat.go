package group

import "dotopia/api/internal/dm"

type Thread struct {
	ID     int64  `json:"id"`
	Office int64  `json:"office"`
	Name   string `json:"name"`
	Unread int    `json:"unread"`
	Joined int64  `json:"joined"`
}

type History struct {
	dm.Page
	Members Members `json:"members"`
	Joined  int64   `json:"joined"`
}
