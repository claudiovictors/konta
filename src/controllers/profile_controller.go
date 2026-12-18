package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/models"
	"github.com/claudiovictorsd/konta/src/utils"
	"github.com/go-sql-driver/mysql"
)

type ProfileController struct {
	Db *sql.DB
}

func NewProfileController(database *sql.DB) *ProfileController {
	return &ProfileController{Db: database}
}

// Update validates and updates the user's profile information and avatar.
func (p *ProfileController) Update(c *latte.Ctx) error {
	name := strings.TrimSpace(c.Form("full_name", ""))
	email := strings.TrimSpace(c.Form("email", ""))

	if name == "" || email == "" {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Por favor, preencha todos os campos.",
		})
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Introduza um endereço de e-mail válido.",
		})
	}

	currentUser, ok := c.Get("user").(models.User)
	if !ok {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível identificar a sua conta. Inicie sessão novamente.",
		})
	}

	avatar, avatarErr := c.FormFileE("avatar")
	if avatarErr != nil && !errors.Is(avatarErr, http.ErrMissingFile) {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível processar a imagem seleccionada.",
		})
	}

	if avatarErr != nil {
		avatar = nil
	}

	var avatarPath string

	if avatar != nil {
		if avatar.Size > 5*1024*1024 {
			return c.JSON(latte.M{
				"status":  "error",
				"message": "A imagem não pode exceder 5 MB.",
			})
		}

		mimeTypes := []string{".jpg", ".jpeg", ".png", ".webp", ".svg"}

		if !utils.CheckMimeType(avatar.Ext(), mimeTypes) {
			return c.JSON(latte.M{
				"status":  "error",
				"message": "Formato de imagem não suportado. Utilize JPG, JPEG, PNG, SVG ou WEBP.",
			})
		}

		filename := fmt.Sprintf(
			"%d_%d%s",
			currentUser.ID,
			time.Now().UnixNano(),
			avatar.Ext(),
		)

		savedPath, err := c.Move("public/uploads", avatar, filename)
		if err != nil {
			return c.JSON(latte.M{
				"status":  "error",
				"message": "Não foi possível guardar a imagem. Tente novamente.",
			})
		}

		avatarPath = "/uploads/" + filepath.Base(savedPath)
	}

	tx, err := p.Db.BeginTx(c.Context(), nil)
	if err != nil {
		removeAvatar(avatarPath)

		return c.JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível actualizar o perfil. Tente novamente.",
		})
	}

	defer tx.Rollback()

	_, err = tx.ExecContext(
		c.Context(),
		"UPDATE users SET name = ?, email = ? WHERE id = ?",
		name,
		email,
		currentUser.ID,
	)

	if err != nil {
		removeAvatar(avatarPath)

		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
			return c.JSON(latte.M{
				"status":  "error",
				"message": "Este endereço de e-mail já está associado a outra conta.",
			})
		}

		return c.JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível actualizar os seus dados. Tente novamente.",
		})
	}

	oldAvatar := ""

	if avatarPath != "" {
		var profileID int64

		err = tx.QueryRowContext(
			c.Context(),
			"SELECT id, avatar FROM profile WHERE user_id = ? ORDER BY id LIMIT 1",
			currentUser.ID,
		).Scan(&profileID, &oldAvatar)

		switch {
		case err == nil:
			_, err = tx.ExecContext(
				c.Context(),
				"UPDATE profile SET avatar = ? WHERE id = ?",
				avatarPath,
				profileID,
			)

			if err != nil {
				removeAvatar(avatarPath)

				return c.JSON(latte.M{
					"status":  "error",
					"message": "Não foi possível actualizar a foto de perfil.",
				})
			}

		case errors.Is(err, sql.ErrNoRows):
			_, err = tx.ExecContext(
				c.Context(),
				"INSERT INTO profile (user_id, avatar) VALUES (?, ?)",
				currentUser.ID,
				avatarPath,
			)

			if err != nil {
				removeAvatar(avatarPath)

				return c.JSON(latte.M{
					"status":  "error",
					"message": "Não foi possível guardar a foto de perfil.",
				})
			}

		default:
			removeAvatar(avatarPath)

			return c.JSON(latte.M{
				"status":  "error",
				"message": "Não foi possível actualizar a foto de perfil.",
			})
		}
	}

	if err = tx.Commit(); err != nil {
		removeAvatar(avatarPath)

		return c.JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível guardar as alterações. Tente novamente.",
		})
	}

	if avatarPath != "" {
		removeAvatar(oldAvatar)
	}

	c.Set("user", models.User{
		ID:    currentUser.ID,
		Name:  name,
		Email: email,
	})

	return c.JSON(latte.M{
		"status":  "success",
		"message": "O seu perfil foi actualizado com sucesso!",
	})
}

// removeAvatar deletes a previously uploaded avatar from storage.
func removeAvatar(avatarPath string) {
	if !strings.HasPrefix(avatarPath, "/uploads/") {
		return
	}

	filename := filepath.Base(avatarPath)

	if filename == "default.jpeg" {
		return
	}

	_ = os.Remove(filepath.Join("public", "uploads", filename))
}
