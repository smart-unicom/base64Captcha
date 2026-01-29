package base64Captcha

// Driver 验证码驱动接口
// 用于验证码引擎生成验证码内容
type Driver interface {
	// DrawCaptcha 绘制验证码图像/音频
	DrawCaptcha(content string) (item Item, err error)
	// GenerateIdQuestionAnswer 生成随机的验证码ID、问题内容和答案
	GenerateIdQuestionAnswer() (id, q, a string)
}
