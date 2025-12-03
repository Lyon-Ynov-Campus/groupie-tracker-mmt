package musica

import "fmt"

func test(userInfos *UserInfos) {
	fmt.Println(userInfos.Username)
	fmt.Println(userInfos.Email)
	fmt.Println(userInfos.Password)
	fmt.Println(userInfos.ConfPassword)
	fmt.Println(userInfos.VerifMDP)
}
