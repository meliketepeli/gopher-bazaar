package handlers

import "strconv"

func trimFloat(f float64) string { return strconv.FormatFloat(f, 'f', 2, 64) }
