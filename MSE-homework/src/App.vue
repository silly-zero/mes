<script setup>
import { ref } from 'vue'

const isCollapse = ref(false)
const activeIndex = ref('1')
</script>

<template>
  <div class="common-layout">
    <el-container class="container">
      <!-- 侧边菜单栏 -->
      <el-aside :width="isCollapse ? '62px' : '200px'" class="aside">
        <div class="logo-container">
          <h2 v-show="!isCollapse">MSE系统</h2>
          <h2 v-show="isCollapse">MSE</h2>
        </div>
        <el-menu
          :default-active="activeIndex"
          class="el-menu-vertical"
          :collapse="isCollapse"
          background-color="#304156"
          text-color="#fff"
          active-text-color="#ffd04b"
          router
        >
          <el-menu-item index="1" route="/material">
            <el-icon><el-icon-menu /></el-icon>
            <template #title>物料管理</template>
          </el-menu-item>
          <el-menu-item index="2" route="/bom">
            <el-icon><el-icon-document /></el-icon>
            <template #title>产品BOM管理</template>
          </el-menu-item>
          <el-menu-item index="3" route="/produce">
            <el-icon><el-icon-document /></el-icon>
            <template #title>生产任务管理</template>
          </el-menu-item>
        </el-menu>
      </el-aside>

      <el-container>
        <!-- 顶部区域 -->
        <el-header class="header">
          <div class="header-left">
            <el-icon class="collapse-btn" @click="isCollapse = !isCollapse">
              <el-icon-fold v-if="!isCollapse" />
              <el-icon-expand v-else />
            </el-icon>
          </div>
          <div class="header-right">
            <el-dropdown>
              <span class="el-dropdown-link">
                管理员
                <el-icon class="el-icon--right"><el-icon-arrow-down /></el-icon>
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item>个人信息</el-dropdown-item>
                  <el-dropdown-item>退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </el-header>

        <!-- 内容区域 -->
        <el-main class="main">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<style scoped>
.container {
  height: 100vh;
}

.aside {
  background-color: #304156;
  transition: width 0.3s;
  overflow: hidden;
}

.logo-container {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.el-menu-vertical:not(.el-menu--collapse) {
  width: 210px;
}

.header {
  background-color: #fff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);
}

.header-left {
  display: flex;
  align-items: center;
}

.collapse-btn {
  font-size: 20px;
  cursor: pointer;
  margin-right: 20px;
}

.main {
  background-color: #f0f2f5;
  padding: 20px;
}
</style>
