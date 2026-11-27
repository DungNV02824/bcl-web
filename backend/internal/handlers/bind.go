// Package handlers chứa các HTTP handler (tầng presentation). Handler chỉ làm
// nhiệm vụ đọc/validate input, gọi service và ghi response theo envelope chuẩn.
package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"bcl-web/backend/internal/utils"
	"bcl-web/backend/internal/validators"
)

// maxBodyBytes giới hạn kích thước body JSON (1 MiB).
const maxBodyBytes = 1 << 20

// normalizer được cài đặt bởi các DTO cần chuẩn hoá dữ liệu (trim, lowercase...)
// trước khi validate.
type normalizer interface {
	Normalize()
}

// bindJSON decode body JSON vào dst, gọi Normalize (nếu có) rồi validate theo
// binding tag. Trả về *utils.AppError phù hợp khi lỗi:
//   - body rỗng / sai cú pháp / sai kiểu / quá lớn -> BAD_REQUEST
//   - vi phạm binding tag -> VALIDATION_ERROR kèm details field -> message
func bindJSON(c *gin.Context, dst any) error {
	if c.Request.Body == nil || c.Request.Body == http.NoBody {
		return utils.ErrBadRequest("Request body không được để trống")
	}

	body := http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	if err := json.NewDecoder(body).Decode(dst); err != nil {
		return decodeError(err)
	}

	if n, ok := dst.(normalizer); ok {
		n.Normalize()
	}

	if err := binding.Validator.ValidateStruct(dst); err != nil {
		if details := validators.Translate(err); details != nil {
			return utils.ErrValidation(details)
		}
		return utils.ErrBadRequest("Request body không hợp lệ").WithErr(err)
	}
	return nil
}

func decodeError(err error) error {
	var (
		syntaxErr   *json.SyntaxError
		typeErr     *json.UnmarshalTypeError
		maxBytesErr *http.MaxBytesError
	)
	switch {
	case errors.Is(err, io.EOF):
		return utils.ErrBadRequest("Request body không được để trống").WithErr(err)
	case errors.As(err, &maxBytesErr):
		return utils.ErrBadRequest("Request body quá lớn").WithErr(err)
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		return utils.ErrBadRequest("Request body không phải JSON hợp lệ").WithErr(err)
	case errors.As(err, &typeErr):
		return utils.ErrBadRequest("Trường " + typeErr.Field + " sai kiểu dữ liệu").WithErr(err)
	default:
		return utils.ErrBadRequest("Request body không hợp lệ").WithErr(err)
	}
}
