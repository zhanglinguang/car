<template>
  <view class="register-page">
    <u-form :model="form" label-width="80">

      <!-- 手机号 -->
      <u-form-item label="手机号" required>
        <u-input
          v-model.trim="form.mobile"
          placeholder="请输入手机号"
          type="number"
        />
      </u-form-item>

      <!-- 密码（明文） -->
      <u-form-item label="密码" required>
        <u-input
          v-model.trim="form.password"
          type="text"
          placeholder="请输入密码"
          autocomplete="off"
          autocorrect="off"
          autocapitalize="none"
          spellcheck="false"
        />
      </u-form-item>

      <!-- 确认密码（明文） -->
      <u-form-item label="确认密码" required>
        <u-input
          v-model.trim="form.confirmPassword"
          type="text"
          placeholder="请再次输入密码"
          autocomplete="off"
          autocorrect="off"
          autocapitalize="none"
          spellcheck="false"
        />
      </u-form-item>

      <!-- 注册按钮 -->
      <view class="btn-box">
        <u-button
          type="primary"
          shape="circle"
          :loading="loading"
          @tap="handleRegister"
        >
          注册
        </u-button>
      </view>

    </u-form>
  </view>
</template>

<script>
import api from '@/api/user.js'

export default {
  data() {
    return {
      form: { mobile: '', password: '', confirmPassword: '' },
      loading: false
    }
  },
  methods: {
    // 判断是否连续数字或连续字母
    isSequential(str) {
      if (!str) return false
      const codes = str.split('').map(c => c.charCodeAt(0))
      // 判断是否全是数字或全是字母
      const isAllNum = /^[0-9]+$/.test(str)
      const isAllLetter = /^[a-zA-Z]+$/.test(str)
      if (!isAllNum && !isAllLetter) return false

      // 检查是否连续递增或递减
      let ascending = true
      let descending = true
      for (let i = 1; i < codes.length; i++) {
        if (codes[i] !== codes[i - 1] + 1) ascending = false
        if (codes[i] !== codes[i - 1] - 1) descending = false
      }
      return ascending || descending
    },

    async handleRegister() {
      // 表单验证
      const mobileReg = /^1[3-9]\d{9}$/
      if (!mobileReg.test(this.form.mobile)) {
        uni.showToast({ title: '手机号格式不正确', icon: 'none' })
        return
      }
      if (this.form.password.length < 6) {
        uni.showToast({ title: '密码长度不能小于6位', icon: 'none' })
        return
      }
      if (this.isSequential(this.form.password)) {
        uni.showToast({ title: '密码不能是连续数字或字母', icon: 'none' })
        return
      }
      if (this.form.password !== this.form.confirmPassword) {
        uni.showToast({ title: '两次密码输入不一致', icon: 'none' })
        return
      }

      // 通过验证后发送注册请求
      this.loading = true
      try {
        await api.register({
          mobile: this.form.mobile,
          password: this.form.password
        })
        uni.showToast({ title: '注册成功', icon: 'success' })
        setTimeout(() => uni.redirectTo({ url: '/pages/login/index' }), 800)
      } catch (err) {
        uni.showToast({ title: err?.msg || '账号已存在!', icon: 'error' })
      } finally {
        this.loading = false
      }
    }
  }
}
</script>

<style scoped>
.register-page {
  padding: 60rpx 40rpx;
}

.btn-box {
  margin-top: 40rpx;
}

/* 背景渐变，覆盖 iOS 原生灰色背景 */
.u-input input {
  background: linear-gradient(135deg, #f9f9f9, #e6e6ff);
  border-radius: 8rpx;
  padding: 10rpx;
  color: #333;
}
</style>