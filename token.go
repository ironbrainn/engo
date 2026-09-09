package main

type TokenType string

const (
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	DELIMITER TokenType = "DELIMITER"

	CREATE_VAR TokenType = "CREATE_VAR"
)
