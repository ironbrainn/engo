package main

type TokenType string

const (
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	DELIMITER TokenType = "DELIMITER"
)
