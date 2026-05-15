package database

import "golang-auth-assignment/models"

var Users = make(map[string]models.User)

var IDCounter uint = 1