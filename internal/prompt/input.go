package prompt

import "github.com/AlecAivazis/survey/v2"

func CredentialDatabase() (user, password, database string, err error) {

	err = survey.AskOne(&survey.Input{
		Message: "👤 Usuário do banco:",
		Default: "root",
	}, &user)

	if err != nil {
		return
	}

	err = survey.AskOne(&survey.Password{
		Message: "🔑 Senha do banco:",
	}, &password)

	if err != nil {
		return
	}

	err = survey.AskOne(&survey.Input{
		Message: "🗄️ Nome do banco de dados:",
		Default: "meubanco",
	}, &database)

	return
}
