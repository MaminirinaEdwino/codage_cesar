package module 

func DecryptPosition(encrypt int, key int) int {
	return (encrypt - key)%26
}

func DecryptWithUnkownkey(data string) {

	
}