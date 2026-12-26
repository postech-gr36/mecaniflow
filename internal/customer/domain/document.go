package domain

import "strings"

var documentMask = strings.NewReplacer(".", "", "-", "", "/", "", " ", "")

func NormalizeDocument(document string) string {
	return strings.ToUpper(documentMask.Replace(document))
}

func IsValidDocument(document string) bool {
	switch len(document) {
	case 11:
		return isValidCPF(document)
	case 14:
		return isValidCNPJ(document)
	default:
		return false
	}
}

func isValidCPF(cpf string) bool {
	for i := 0; i < len(cpf); i++ {
		if cpf[i] < '0' || cpf[i] > '9' {
			return false
		}
	}
	if allEqual(cpf) {
		return false
	}

	return cpf[9] == cpfDigit(cpf[:9]) && cpf[10] == cpfDigit(cpf[:10])
}

func cpfDigit(base string) byte {
	sum := 0
	weight := len(base) + 1
	for i := 0; i < len(base); i++ {
		sum += int(base[i]-'0') * (weight - i)
	}
	return checkDigit(sum)
}

func isValidCNPJ(cnpj string) bool {
	for i := range 12 {
		c := cnpj[i]
		if (c < '0' || c > '9') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	if allEqual(cnpj) {
		return false
	}

	return cnpj[12] == cnpjDigit(cnpj[:12]) && cnpj[13] == cnpjDigit(cnpj[:13])
}

func cnpjDigit(base string) byte {
	sum := 0
	weight := 2
	for i := len(base) - 1; i >= 0; i-- {
		sum += int(base[i]-'0') * weight
		weight++
		if weight > 9 {
			weight = 2
		}
	}
	return checkDigit(sum)
}

func checkDigit(sum int) byte {
	rest := sum % 11
	if rest < 2 {
		return '0'
	}
	return byte('0' + 11 - rest)
}

func allEqual(s string) bool {
	return strings.Count(s, s[:1]) == len(s)
}
