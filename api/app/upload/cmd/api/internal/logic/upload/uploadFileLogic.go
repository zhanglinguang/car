package upload

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"github.com/pkg/errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"car/app/upload/cmd/api/internal/svc"
	"car/app/upload/cmd/api/internal/types"

	"github.com/disintegration/imaging"
	"github.com/zeromicro/go-zero/core/logx"
)

type UploadFileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadFileLogic {
	return &UploadFileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UploadFileLogic) UploadFile(req *types.UploadFileReq, r *http.Request) (*types.UploadFileResp, error) {
	// 获取上传文件
	file, header, err := r.FormFile("file")
	if err != nil {
		return nil, errors.Wrapf(err, "upload file %s bizId=%s failed", header.Filename, req.BizId)
	}
	defer file.Close()

	// 读取文件到内存（小文件可行）
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, errors.Wrapf(err, "read file %s failed", header.Filename)
	}

	// 图片解码
	srcImg, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.Wrapf(err, "decode image %s failed", header.Filename)
	}

	// 根据 BizId 设置裁剪尺寸
	var width, height int
	switch req.BizId {
	case "avatar":
		width, height = 100, 100
	case "banner":
		width, height = 300, 150
	default:
		width, height = 200, 200 // 默认尺寸
	}
	// 裁剪成 100x100 居中
	croppedImg := imaging.Fill(srcImg, width, height, imaging.Center, imaging.Lanczos)

	// 文件名唯一化（MD5+时间戳）
	hash := md5.Sum(data)
	hashStr := hex.EncodeToString(hash[:])
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		if format == "jpeg" {
			ext = ".jpg"
		} else {
			ext = "." + format
		}
	}
	ext = strings.ToLower(ext)
	filename := fmt.Sprintf("%s_%d%s", hashStr[:8], time.Now().Unix(), ext)

	// 创建业务子目录
	uploadDir := filepath.Join(l.svcCtx.Config.UploadDir, req.BizId)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, errors.Wrapf(err, "create dir failed for bizId=%s", req.BizId)
	}

	filePath := filepath.Join(uploadDir, filename)

	// 保存裁剪后的图片
	out, err := os.Create(filePath)
	if err != nil {
		return nil, errors.Wrapf(err, "create file failed: %s", filename)
	}

	defer out.Close()

	switch strings.ToLower(format) {
	case "jpeg", "jpg":
		err = jpeg.Encode(out, croppedImg, &jpeg.Options{Quality: 90})
	case "png":
		err = png.Encode(out, croppedImg)
	default:
		return nil, errors.Wrapf(err, "unsupported format: %s", format)
	}
	if err != nil {
		return nil, errors.Wrapf(err, "encode image failed: %s", filename)
	}

	// 获取裁剪后文件大小
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, errors.Wrapf(err, "stat file failed: %s", filename)
	}
	size := info.Size()

	// 返回 URL
	url := fmt.Sprintf("/images/%s/%s", req.BizId, filename)

	return &types.UploadFileResp{
		Url:   url,
		Name:  header.Filename,
		Size:  size,
		BizId: req.BizId,
	}, nil
}
