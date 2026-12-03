// 本文件验证 Load 在启动期的拦截能力：非法 APP_ENV、缺失的必填项，以及写坏的 .env，
// 都必须当场失败，而不是让进程带着默认值或半生效的配置跑起来。
package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cgin/internal/config"
)

// setRequiredEnv 提供全部必填项，使断言只围绕被测的那一条失败原因展开。
// 它们走的是进程环境，因此真实 shell 里的取值都会被盖掉。
func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DB_URL", "postgres://app:secret@127.0.0.1:5432/cgin?sslmode=disable")
	t.Setenv("REDIS_URL", "redis://127.0.0.1:6379/0")
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
}

// unsetEnv 真正摘掉这些变量，用例结束后还原。
//
// required 标签问的是"变量有没有设置"，把值设成空串并不等价，因此这里必须 Unsetenv。
// 还原只能用 os.Setenv：t.Setenv 是"立即设置 + 用例结束还原"，而这里需要的正是相反的顺序。
func unsetEnv(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		previous, existed := os.LookupEnv(name)
		require.NoError(t, os.Unsetenv(name))
		if !existed {
			continue
		}
		t.Cleanup(func() {
			//nolint:usetesting // t.Setenv 会在调用当下就设置，等于立刻抵消上面的 Unsetenv
			_ = os.Setenv(name, previous)
		})
	}
}

// TestLoadRejectsUnknownAppEnv 锁定 APP_ENV 的取值白名单。
//
// 除拼写错误外，这里特意包含大小写写错的取值——它同样会被静默当成"非本地、非生产"，
// 让本地的调试便利与生产的收敛性同时失效。
func TestLoadRejectsUnknownAppEnv(t *testing.T) {
	for _, env := range []string{"Producton", "PRODUCTION", "prod", "dev", "local/../production"} {
		t.Run(env, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("APP_ENV", env)

			_, err := config.Load()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "APP_ENV")
		})
	}
}

// TestLoadAcceptsKnownAppEnvs 是上一条的对照组。
func TestLoadAcceptsKnownAppEnvs(t *testing.T) {
	for _, env := range []string{"local", "development", "test", "staging", "production"} {
		t.Run(env, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("APP_ENV", env)
			if env == "production" {
				// 生产环境禁止通配来源，本地 .env 里的 * 会在此被拦下，
				// 因此该用例必须显式给出真实来源（见 TestLoadRejectsWildcardCORSInProduction）。
				t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com")
				// 生产环境同样不接受日志/假短信驱动（会把验证码写进日志），必须指向真实服务商。
				t.Setenv("NOTIFICATION_SMS_DRIVER", "aliyun")
				t.Setenv("NOTIFICATION_SMS_ALIYUN_ACCESS_KEY_ID", "test-ak")
				t.Setenv("NOTIFICATION_SMS_ALIYUN_ACCESS_KEY_SECRET", "test-sk")
			}

			cfg, err := config.Load()
			require.NoError(t, err)
			assert.Equal(t, env, cfg.App.Env)
		})
	}
}

// TestLoadRejectsDebugSMSDriverInProduction 锁定生产环境不得使用日志/内存假短信驱动。
//
// 这两类驱动在开发期很方便，但在生产会把手机号与验证码明文写进日志（log），
// 或让验证码根本不发出去却回执成功（mock）——两者都必须当场拦下。
func TestLoadRejectsDebugSMSDriverInProduction(t *testing.T) {
	for _, driver := range []string{"log", "mock", "LOG"} {
		t.Run(driver, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("APP_ENV", "production")
			t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com")
			t.Setenv("NOTIFICATION_SMS_DRIVER", driver)

			_, err := config.Load()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "notification_sms_driver")
		})
	}

	// 留空时归一为 none：不注册任何驱动，既不泄漏也不阻塞启动。
	t.Run("留空时归一为 none", func(t *testing.T) {
		setRequiredEnv(t)
		t.Setenv("APP_ENV", "production")
		t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com")
		t.Setenv("NOTIFICATION_SMS_DRIVER", "")

		cfg, err := config.Load()
		require.NoError(t, err)
		assert.Equal(t, "none", cfg.Notification.SMS.Driver)
	})
}

// TestLoadRejectsWildcardCORSInProduction 锁定生产环境禁止通配跨域来源。
// 通配意味着任意站点都能调用该 API，且它不会报错、只是安静地放行，必须在启动期拦下。
func TestLoadRejectsWildcardCORSInProduction(t *testing.T) {
	t.Run("生产环境拒绝通配", func(t *testing.T) {
		setRequiredEnv(t)
		t.Setenv("APP_ENV", "production")
		t.Setenv("CORS_ALLOWED_ORIGINS", "*")

		_, err := config.Load()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "CORS_ALLOWED_ORIGINS")
	})

	t.Run("非生产环境允许通配", func(t *testing.T) {
		setRequiredEnv(t)
		t.Setenv("APP_ENV", "local")
		t.Setenv("CORS_ALLOWED_ORIGINS", "*")

		cfg, err := config.Load()
		require.NoError(t, err)
		assert.Equal(t, []string{"*"}, cfg.CORS.AllowedOrigins)
	})
}

// TestLoadRejectsMalformedCORSOrigins 锁定来源白名单的格式校验：
// 多写一个逗号或漏写 scheme 都会静默地不让任何来源通过，排障时极难定位。
func TestLoadRejectsMalformedCORSOrigins(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "多余逗号", raw: "https://a.com,"},
		{name: "缺少 scheme", raw: "a.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("APP_ENV", "local")
			t.Setenv("CORS_ALLOWED_ORIGINS", tt.raw)

			_, err := config.Load()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "CORS_ALLOWED_ORIGINS")
		})
	}
}

// TestLoadRequiresConnectionSettings 锁定字段上的 required 标签：三个连接与签名相关的
// 必填项缺一不可，且报错要点名是哪一个，否则运维只能靠猜。
func TestLoadRequiresConnectionSettings(t *testing.T) {
	for _, name := range []string{"DB_URL", "REDIS_URL", "JWT_SECRET"} {
		t.Run(name, func(t *testing.T) {
			setRequiredEnv(t)
			unsetEnv(t, name)

			_, err := config.Load()
			require.Error(t, err)
			assert.Contains(t, err.Error(), name)
		})
	}
}

// TestLoadRejectsEmptyRequiredEnv 锁定 env 标签里的 notEmpty 选项：把值设成空串不算
// "提供了"。少了它，空串会一路走到解析 DSN 或签名令牌时才炸，报错点离原因很远。
func TestLoadRejectsEmptyRequiredEnv(t *testing.T) {
	for _, name := range []string{"DB_URL", "REDIS_URL", "JWT_SECRET"} {
		t.Run(name, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv(name, "")

			_, err := config.Load()
			require.Error(t, err)
			assert.Contains(t, err.Error(), name)
		})
	}
}

// TestLoadReportsMalformedDotEnv 锁定"文件写坏必须报错"。
//
// 被吞掉的格式错误会表现为"一批必填项突然缺失"，让人往环境没配好的方向排查，
// 而真正的原因是文件本身。
func TestLoadReportsMalformedDotEnv(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, ".env"),
		[]byte("MAIL_FROM_NAME=\"unterminated\n"),
		0o600,
	))
	t.Chdir(dir)
	setRequiredEnv(t)

	_, err := config.Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), ".env", "报错应当指向文件本身")
}

// TestLoadLayeredDotEnvAndGodotenvSyntax 验证 4 层环境文件覆盖顺序、test 环境跳过 .env.local、
// godotenv 语法（行内注释/多行值/转义）以及不污染进程全局 os.Environ()。
func TestLoadLayeredDotEnvAndGodotenvSyntax(t *testing.T) {
	t.Run("四层按优先级叠加且进程环境变量优先级最高", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		setRequiredEnv(t)
		unsetEnv(t, "APP_ENV", "APP_NAME", "LOG_LEVEL", "MAIL_FROM_NAME", "APP_PORT")

		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte(
			"APP_ENV=development\n"+
				"APP_NAME=from-base # 行内注释应被忽略\n"+
				"LOG_LEVEL=warn\n"+
				"MAIL_FROM_NAME=base-mailer\n"+
				"APP_PORT=3300\n",
		), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.local"), []byte(
			"APP_NAME=from-local\n"+
				"LOG_LEVEL=info\n"+
				"MAIL_FROM_NAME=local-mailer\n",
		), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.development"), []byte(
			"LOG_LEVEL=debug\n"+
				"MAIL_FROM_NAME=dev-mailer\n",
		), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.development.local"), []byte(
			"MAIL_FROM_NAME=\"line1\\nline2\"\n",
		), 0o600))

		t.Setenv("APP_PORT", "4400")

		cfg, err := config.Load()
		require.NoError(t, err)
		assert.Equal(t, "development", cfg.App.Env)
		assert.Equal(t, "from-local", cfg.App.Name)
		assert.Equal(t, "debug", cfg.Log.Level)
		assert.Equal(t, "line1\nline2", cfg.Mail.FromName)
		assert.Equal(t, 4400, cfg.App.Port)

		// godotenv.Read 不得通过 os.Setenv 污染进程级环境变量
		_, leaked := os.LookupEnv("MAIL_FROM_NAME")
		assert.False(t, leaked, "读取 .env 系列文件不得写入进程全局 os.Environ")
	})

	t.Run("APP_ENV=test 跳过 .env.local 但仍叠加 .env.test 与 .env.test.local", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		setRequiredEnv(t)
		unsetEnv(t, "APP_NAME", "LOG_LEVEL", "MAIL_FROM_NAME")
		t.Setenv("APP_ENV", "test")

		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte(
			"APP_NAME=from-base\nLOG_LEVEL=info\nMAIL_FROM_NAME=base-mailer\n",
		), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.local"), []byte(
			"APP_NAME=should-be-skipped\n",
		), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.test"), []byte(
			"LOG_LEVEL=error\n",
		), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.test.local"), []byte(
			"MAIL_FROM_NAME=test-local-mailer\n",
		), 0o600))

		cfg, err := config.Load()
		require.NoError(t, err)
		assert.Equal(t, "from-base", cfg.App.Name)
		assert.Equal(t, "error", cfg.Log.Level)
		assert.Equal(t, "test-local-mailer", cfg.Mail.FromName)
	})

	t.Run("进程环境变量 APP_ENV 覆盖 .env 的 test 时仍加载 .env.local", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		setRequiredEnv(t)
		unsetEnv(t, "APP_NAME")
		t.Setenv("APP_ENV", "development")

		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_ENV=test\nAPP_NAME=from-base\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.local"), []byte("APP_NAME=from-local\n"), 0o600))

		cfg, err := config.Load()
		require.NoError(t, err)
		assert.Equal(t, "development", cfg.App.Env)
		assert.Equal(t, "from-local", cfg.App.Name)
	})

	t.Run("APP_ENV=local 时不读取 .env.local.local", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		setRequiredEnv(t)
		unsetEnv(t, "APP_NAME")
		t.Setenv("APP_ENV", "local")

		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.local"), []byte("APP_NAME=local-only\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.local.local"), []byte("APP_NAME=ignored\n"), 0o600))

		cfg, err := config.Load()
		require.NoError(t, err)
		assert.Equal(t, "local-only", cfg.App.Name)
	})

	t.Run("支持多行引号与行内注释且叠加层报错携带文件名", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		setRequiredEnv(t)
		unsetEnv(t, "APP_ENV", "APP_NAME", "MAIL_FROM_NAME")

		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), []byte(
			"APP_NAME=cgin # 注释\n"+
				"MAIL_FROM_NAME=\"multi\nline\"\n",
		), 0o600))

		cfg, err := config.Load()
		require.NoError(t, err)
		assert.Equal(t, "cgin", cfg.App.Name)
		assert.Equal(t, "multi\nline", cfg.Mail.FromName)

		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.local"), []byte("BROKEN=\"unterminated\n"), 0o600))
		_, err = config.Load()
		require.Error(t, err)
		assert.Contains(t, err.Error(), ".env.local")
	})
}
