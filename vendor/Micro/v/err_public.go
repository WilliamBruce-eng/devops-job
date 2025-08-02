package v

import "Micro/plugin/errno"

var (
	ErrBind = &errno.Error{
		Code:       "ErrBind",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "Request parameter error",
			"zh-CN": "请求参数错误",
		},
	}

	ErrValidation = &errno.Error{
		Code:       "ErrValidation",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "Request parameter verification failed",
			"zh-CN": "请求参数校验失败",
		},
	}

	ErrEncrypt = &errno.Error{
		Code:       "ErrEncrypt",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "Request parameter verification failed",
			"zh-CN": "请求参数校验失败",
		},
	}

	ErrDataParse = &errno.Error{
		Code:       "ErrDataParse",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "Data parse error",
			"zh-CN": "数据解析失败",
		},
	}

	ErrDatabase = &errno.Error{
		Code:       "ErrDatabase",
		StatusCode: 500,
		Message: map[string]string{
			"en":    "Database error",
			"zh-CN": "数据库错误",
		},
	}

	ErrRecordNotFound = &errno.Error{
		Code:       "ErrRecordNotFound",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "Record or resource do not exist",
			"zh-CN": "记录或资源不存在",
		},
	}

	ErrIamForbidden = &errno.Error{
		Code:       "ErrIamForbidden",
		StatusCode: 403,
		Message: map[string]string{
			"en":    "Record or resource do not exist",
			"zh-CN": "记录或资源不存在",
		},
	}

	ErrPasswordIncorrect = &errno.Error{
		Code:       "ErrPasswordIncorrect",
		StatusCode: 403,
		Message: map[string]string{
			"en":    "Record or resource do not exist",
			"zh-CN": "记录或资源不存在",
		},
	}

	ErrTokenParse = &errno.Error{
		Code:       "ErrTokenParse",
		StatusCode: 401,
		Message: map[string]string{
			"en":    "Token parse failed",
			"zh-CN": "Token解析失败",
		},
	}

	ErrTokenSign = &errno.Error{
		Code:       "ErrTokenSign",
		StatusCode: 500,
		Message: map[string]string{
			"en":    "Error generating user token",
			"zh-CN": "生成用户Token时出错",
		},
	}

	ErrAccessTokenExpired = &errno.Error{
		Code:       "ErrAccessTokenExpired",
		StatusCode: 403,
		Message: map[string]string{
			"en":    "access_token is expired",
			"zh-CN": "access_token已失效，请重新登录",
		},
	}

	ErrRefreshTokenExpired = &errno.Error{
		Code:       "ErrRefreshTokenExpired",
		StatusCode: 403,
		Message: map[string]string{
			"en":    "refresh_token is expired",
			"zh-CN": "refresh_token已失效，请重新登录",
		},
	}

	ErrTokenInvalid = &errno.Error{
		Code:       "ErrTokenInvalid",
		StatusCode: 403,
		Message: map[string]string{
			"en":    "The token was invalid(Cannot request API directly via refresh_token)",
			"zh-CN": "非法Token（不能通过refresh_token 直接请求API）",
		},
	}

	ErrMissingAuthorization = &errno.Error{
		Code:       "ErrMissingAuthorization",
		StatusCode: 401,
		Message: map[string]string{
			"en":    "Error missing authorization",
			"zh-CN": "未找到认证信息",
		},
	}

	ErrAuthentication = &errno.Error{
		Code:       "ErrAuthentication",
		StatusCode: 401,
		Message: map[string]string{
			"en":    "Authentication failed, wrong username or password",
			"zh-CN": "认证失败，用户名或密码错误",
		},
	}

	ErrRateLimit = &errno.Error{
		Code:       "ErrRateLimit",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "Rate limit",
			"zh-CN": "速率限制",
		},
	}

	ErrMasscanNotInstalled = &errno.Error{
		Code:       "ErrMasscanNotInstalled",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "masscan not installed",
			"zh-CN": "maascan未安装",
		},
	}

	ErrScanTimout = &errno.Error{
		Code:       "ErrScanTimout",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "masscan scan timeout",
			"zh-CN": "maascan扫描超时",
		},
	}

	ErrParseScanOutput = &errno.Error{
		Code:       "ErrParseScanOutput",
		StatusCode: 400,
		Message: map[string]string{
			"en":    "masscan scan output parse failed",
			"zh-CN": "maascan扫描结果解析失败",
		},
	}

	ErrPermission = &errno.Error{
		Code:       "ErrPermission",
		StatusCode: 403,
		Message: map[string]string{
			"en":    "Permission denied",
			"zh-CN": "拒绝访问",
		},
	}

	ErrThirdParty = &errno.Error{
		Code:       "ErrThirdParty",
		StatusCode: 500,
		Message: map[string]string{
			"en":    "Third party services error",
			"zh-CN": "第三方服务错误",
		},
	}
)
