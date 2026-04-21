package service

import (
	"Findora/internal/app/models"
	"Findora/internal/repository"
	"Findora/pkg/errs"
	"Findora/pkg/utils"
	"errors"
)

func SignIn(userDataCheck, password string) (user models.User, accessToken string, refreshToken string, err error) {
	if userDataCheck == "" {
		return user, "", "", errs.ErrInvalidData
	}

	user, err = repository.GetUserByEmailAndPassword(userDataCheck, password)
	if err != nil {
		if !errors.Is(err, errs.ErrRecordNotFound) {
			return user, "", "", err
		}

		user, err = repository.GetUserByUsernameAndPassword(userDataCheck, password)
		if err != nil {
			if !errors.Is(err, errs.ErrRecordNotFound) {
				return user, "", "", err
			}

			return user, "", "", errs.ErrInvalidCredentials
		}
	}

	accessToken, refreshToken, err = utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		return user, "", "", err
	}

	return user, accessToken, refreshToken, nil
}
