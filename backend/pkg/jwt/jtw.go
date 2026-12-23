package jwt

import (
	"errors"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

// Claims 是装进 Token 里的载荷信息
type Claims struct {
	AccountID               int64 `json:"account_id"`
	jwtlib.RegisteredClaims       //匿名字段，包含过期时间和签发时间
}

// GenerateToken 登录成功后调用：用 secret（秘钥）生成一串有效期 24 小时的 Token
func GenerateToken(accountID int64, secret string) (string, error) {

	//1.构造claims
	// 构造 Claims（claims 就是 payload 的内容）
	claims := Claims{
		AccountID: accountID, // 用户 ID，验签后用于识别请求属于谁（Payload 只是编码非加密，勿放敏感信息）
		RegisteredClaims: jwtlib.RegisteredClaims{
			//NewNumericDate把 Go 标准的 time.Time 时间对象，转换成 JWT 库内部使用的 NumericDate 类型
			ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(24 * time.Hour)), // 过期时间：24 小时后
			IssuedAt:  jwtlib.NewNumericDate(time.Now()),                     // 签发时间：当前
		},
	}

	//2.构造半成品token
	// token目前有头部，有payload,有签名算法，只是还没有正式签名
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)

	//3.用秘钥签名
	// 用 secret 签名，返回 header.payload.signature 三段式字符串
	//Base64URL( HMAC-SHA256(header编码 + "." + payload编码, secret) )
	return token.SignedString([]byte(secret))
}

// ParseToken 中间件调用：校验 Token 是否有效、没过期，并把里面的 AccountID 取出来
func ParseToken(tokenStr, secret string) (*Claims, error) {
	//验签名 → 查过期 → 把 payload 填进 &Claims{},验签名之前会执行回调函数，拿到秘钥

	//tokenStr是base64(p1).base64(p2).base64(p3),这个函数拿到base64(p1)解码，得到header,然后去执行回调函数，检验算法类型是否有问题，没问题回调函数给秘钥，拿到秘钥，将base64(p1).base64(p2)重新签名，得到p3,再base64(p3)，与现在的base64(p3)比较，如果验签通过，再检查是否过期，没过期的话，就将base64（p2）解码并放入claims结构体里，用token.claims就可以访问
	token, err := jwtlib.ParseWithClaims(tokenStr, &Claims{}, func(t *jwtlib.Token) (any, error) {
		//检查算法类型
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, errors.New("不支持的签名方式")
		}
		//返回秘钥
		return []byte(secret), nil
	})

	//Token 格式不对,签名对不上,已过期,回调返回了 error
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	//ok表示断言是否成功，token.Valid表示Token 整体是否有效
	if !ok || !token.Valid {
		return nil, errors.New("无效的 token")
	}
	//都没问题，返回Claims
	return claims, nil
}
