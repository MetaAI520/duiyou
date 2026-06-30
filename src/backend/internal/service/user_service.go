// Package service 实现业务逻辑层。AI原生产品：80%确定性代码（硬规则P6）。
// 用户系统：注册/登录/JWT刷新/资料/隐私设置/未成年人保护。
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/model"
	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/repository"
)

const (
	// smsCodeFixed MVP固定短信验证码（T02.1）。生产环境接真实短信通道。
	smsCodeFixed = "123456"
	// shanghaiTZ 未成年人夜间限制按时区判定（AC-16.2）
	shanghaiTZ = "Asia/Shanghai"
	// birthDateFormat 生日输入格式
	birthDateFormat = "2006-01-02"
)

// UpdateProfileInput 更新资料输入。指针字段为 nil 表示不更新（部分更新）。
type UpdateProfileInput struct {
	Nickname         *string
	AvatarURL        *string
	AvatarEnabled    *bool
	PortraitVisible  *bool
	DataCollectionOK *bool
}

// UserService 用户业务服务。确定性代码，不依赖LLM（硬规则P6/P10）。
type UserService struct {
	repo      repository.UserRepository
	jwtSecret string
	jwtExpire time.Duration
	nowFunc   func() time.Time // 可注入时间，便于测试未成年人时段限制（AC-16.2）
}

// NewUserService 创建用户服务。
func NewUserService(repo repository.UserRepository, jwtSecret string, jwtExpire time.Duration) *UserService {
	return &UserService{
		repo:      repo,
		jwtSecret: jwtSecret,
		jwtExpire: jwtExpire,
		nowFunc:   time.Now,
	}
}

// hashPhone 手机号hash存储（不存明文，T02约束）。MVP用 sha256，生产环境加盐。
func hashPhone(phone string) string {
	h := sha256.Sum256([]byte(phone))
	return hex.EncodeToString(h[:])
}

// Register 注册（T02.1）。验证短信码→检查未注册→创建用户→生成JWT。
// 返回 user（Phone字段json:"-"不返回客户端）+ token。
func (s *UserService) Register(phone, nickname, birthDate, smsCode string) (*model.User, string, error) {
	if smsCode != smsCodeFixed {
		return nil, "", apierrors.New("VALIDATION_ERROR", "验证码错误",
			"短信验证码不正确", "请重新获取验证码")
	}
	birth, err := time.Parse(birthDateFormat, birthDate)
	if err != nil {
		return nil, "", apierrors.New("VALIDATION_ERROR", "生日格式错误",
			"需 YYYY-MM-DD 格式", "请检查生日格式")
	}
	phoneHash := hashPhone(phone)
	// 检查未注册（FindByPhone 返回 ErrNotFound 表示可注册）
	if _, err := s.repo.FindByPhone(phoneHash); err == nil {
		return nil, "", apierrors.New("CONFLICT", "手机号已注册",
			"该手机号已存在账号", "请直接登录或使用其他手机号")
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, "", err
	}
	user := model.NewUser(phoneHash, nickname, birth)
	if err := s.repo.Create(user); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, "", apierrors.New("CONFLICT", "手机号已注册",
				"该手机号已存在账号", "请直接登录")
		}
		return nil, "", err
	}
	token, err := middleware.GenerateToken(s.jwtSecret, user.ID, s.jwtExpire)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

// Login 登录（T02.1）。验证短信码→查找用户→未成年人夜间限制（AC-16.2）→生成JWT。
func (s *UserService) Login(phone, smsCode string) (*model.User, string, error) {
	if smsCode != smsCodeFixed {
		return nil, "", apierrors.New("VALIDATION_ERROR", "验证码错误",
			"短信验证码不正确", "请重新获取验证码")
	}
	phoneHash := hashPhone(phone)
	user, err := s.repo.FindByPhone(phoneHash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, "", apierrors.New("NOT_FOUND", "用户不存在",
				"该手机号未注册", "请先注册")
		}
		return nil, "", err
	}
	// AC-16.2：未成年人 22:00-06:00 禁止使用
	if s.CheckMinorTimeRestriction(user) {
		return nil, "", apierrors.New("FORBIDDEN", "未成年人夜间使用限制",
			"22:00-06:00 禁止使用（AC-16.2）", "请在早上6点后再来")
	}
	token, err := middleware.GenerateToken(s.jwtSecret, user.ID, s.jwtExpire)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

// RefreshToken 刷新JWT（T02.2）。需校验用户仍存在。
func (s *UserService) RefreshToken(userID string) (string, error) {
	if _, err := s.repo.FindByID(userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", apierrors.New("NOT_FOUND", "用户不存在",
				"用户ID无效", "请重新登录")
		}
		return "", err
	}
	token, err := middleware.GenerateToken(s.jwtSecret, userID, s.jwtExpire)
	if err != nil {
		return "", err
	}
	return token, nil
}

// GetProfile 获取当前用户资料（T02）。多租户隔离：查询带 userID（硬规则#12）。
func (s *UserService) GetProfile(userID string) (*model.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "用户不存在",
				"用户ID无效", "请重新登录")
		}
		return nil, err
	}
	return user, nil
}

// UpdateProfile 更新资料/隐私设置（T02.5）。nil 字段不更新。
// 隐私设置：AvatarEnabled（AI替身开关）/PortraitVisible（画像开关）/DataCollectionOK（数据收集许可）。
func (s *UserService) UpdateProfile(userID string, in UpdateProfileInput) (*model.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apierrors.New("NOT_FOUND", "用户不存在",
				"用户ID无效", "请重新登录")
		}
		return nil, err
	}
	if in.Nickname != nil {
		user.Nickname = *in.Nickname
	}
	if in.AvatarURL != nil {
		user.AvatarURL = *in.AvatarURL
	}
	if in.AvatarEnabled != nil {
		user.AvatarEnabled = *in.AvatarEnabled
	}
	if in.PortraitVisible != nil {
		user.PortraitVisible = *in.PortraitVisible
	}
	if in.DataCollectionOK != nil {
		user.DataCollectionOK = *in.DataCollectionOK
	}
	if err := s.repo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

// CheckMinorTimeRestriction 检查未成年人是否处于禁止使用时段（AC-16.2）。
// 22:00-06:00（上海时间）禁止使用。成年人始终返回 false。
// 返回 true 表示禁止使用。AC-16.3（禁止AI替身+私聊匹配）由调用方据此禁用相关功能。
func (s *UserService) CheckMinorTimeRestriction(user *model.User) bool {
	if !user.IsMinor {
		return false
	}
	loc, err := time.LoadLocation(shanghaiTZ)
	if err != nil {
		loc = time.FixedZone("CST", 8*3600) // 兜底：UTC+8
	}
	hour := s.nowFunc().In(loc).Hour()
	// 22:00-06:00：hour >= 22 或 hour < 6
	return hour >= 22 || hour < 6
}
