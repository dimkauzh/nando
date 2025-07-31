/*
 * Copyright (C) 2024 Dima (@dimkauzh)
 *
 * This file is part of the Nando project, licensed under the Vuelto License V1.
 * Primary License: GNU GPLv3 or later (see <https://www.gnu.org/licenses/>).
 * If unmaintained, this software defaults to the MIT License as per Vuelto License V1.
 *
 * Distributed WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
 */

package nando

import (
	"os"

	"github.com/joho/godotenv"
)

func LoadFromEnv(VarName string) (string, error) {
	err := godotenv.Load(".env")
	if err != nil {
		return "", err
	}

	return os.Getenv(VarName), nil
}
