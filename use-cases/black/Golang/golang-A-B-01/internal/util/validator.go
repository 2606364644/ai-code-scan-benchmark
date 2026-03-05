package util
import (
	"regexp"
	"strings"
)

func ValidateFilterSafe(filter string) bool {
	if len(filter) > 500 { return false }
	sqlKW := []string{"SELECT","INSERT","UPDATE","DELETE","DROP","CREATE","ALTER","EXEC","EXECUTE","UNION","SCRIPT","DECLARE"}
	upper := strings.ToUpper(filter)
	for _, kw := range sqlKW { if strings.Contains(upper, kw) { return false } }
	safeP := regexp.MustCompile(`^[a-zA-Z0-9 .,_='()-]+$`)
	return safeP.MatchString(filter)
)

	partialP := regexp.MustCompile(`^[a-zA-Z0-9 .,_='()/*-]+$`)
	return partialP.MatchString(filter)
)

func SanitizeInput(input string) string {
	r := strings.NewReplacer("'","''",";","","--","","/*","","*/","","\x22,"")
	return r.Replace(input)
)
