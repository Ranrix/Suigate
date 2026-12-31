<template>
  <div class="user-page list-page-bg">
    <!-- 顶部 -->
    <div class="page-header">
      <!-- <div>
        <div class="title">
          用户管理
        </div> 
      </div> -->
      <el-button type="primary" :icon="Plus" v-permission="'system:user:add'" @click="handleAdd">
        {{ t('user.add') }}
      </el-button>
    </div>

    <!-- 搜索 -->
    <div class="search-panel  list-page-panel">
      <div class="search-left">
        <div class="query-item">
          <span class="query-label">
            {{ t('user.search.keyword') }}
          </span>
          <el-input v-model="search.keyword" :placeholder="t('user.search.keywordPlaceholder')" clearable style="width: 240px" />
        </div>
        <div class="query-item">
          <span class="query-label">
            {{ t('user.search.status') }}
          </span>
          <el-select v-model="search.status" :placeholder="t('user.search.statusPlaceholder')" clearable style="width: 160px">
            <el-option :label="t('status.normal')" :value="1" />
            <el-option :label="t('status.blocked')" :value="0" />
          </el-select>
        </div>
      </div>
      <div class="search-right">
        <el-button type="primary" :icon="Search" @click="handleSearch">
          {{ t('actions.search') }}
        </el-button>
        <el-button :icon="Refresh" @click="resetSearch">
          {{ t('actions.reset') }}
        </el-button>
      </div>
    </div>
    <!-- 表格 -->
    <!-- <el-card shadow="never"> -->
    <!-- <div class="page-header">
      <div>
        <div class="desc">
          用户列表
        </div>
      </div>

      <el-button
        type="primary"
        @click="handleAdd"
      >
        {{ t('user.add') }}
      </el-button>

    </div> -->
    <div class="table-wrapper  list-page-panel">
      <div class="table-content">
        <el-table :data="tableData" height="100%">

          <!-- <el-table-column
          type="selection"
          width="50"
        /> -->

          <el-table-column prop="id" :label="t('user.table.id')" width="80" />
          <!-- 
        <el-table-column
          label="头像"
          width="80" 
        >
         <template #default="{ row }">
            <el-avatar :size="20" :src="row.avatar" />
          </template>
</el-table-column> -->

          <el-table-column prop="username" :label="t('user.table.username')" min-width="140" />
          <el-table-column prop="nickname" :label="t('user.table.nickname')" min-width="140" />
          <el-table-column prop="mobile" :label="t('user.table.mobile')" min-width="160" />
          <el-table-column prop="email" :label="t('user.table.email')" min-width="200" />
          <el-table-column :label="t('user.table.roles')" min-width="144">
            <template #default="{ row }">
              <el-tag v-for="role in row.roles" :key="role.id" size="small" style="margin-right: 6px">
                {{ role.name }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('user.table.status')" width="80">
            <template #default="{ row }">
              <el-tag size="small" :type="row.status === 1 ? 'success' : 'danger'">
                {{ row.status === 1 ? t('status.normal') : t('status.blocked') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('user.table.createdAt')" min-width="160">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column fixed="right" :label="t('user.table.actions')" width="270">
            <template #default="{ row }">
              <el-button size="small" link type="primary" :icon="Edit" @click="handleEdit(row)" v-permission="'system:user:edit'">
                {{ t('actions.edit') }}
              </el-button>
              <el-button size="small" link type="warning" :icon="MagicStick" @click="handleResetPassword(row)">
                {{ t('user.resetPassword.title') }}
              </el-button>
              <el-button size="small" link type="danger" :icon="Delete" @click="handleDelete(row)"
                v-permission="'system:user:delete'">
                {{ t('actions.delete') }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 分页 -->
      <div class="pagination  list-page-panel">
        <el-pagination v-model:current-page="pagination.page" v-model:page-size="pagination.pageSize" background
          layout="total, sizes, prev, pager, next" :page-sizes="[12, 20, 50]" :total="filteredData.length" />
      </div>
    </div>
    <!-- </el-card> -->

    <!-- 新增/编辑 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? t('user.dialog.editTitle') : t('user.dialog.addTitle')" width="520px" :close-on-click-modal="false">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item :label="t('user.dialog.username')" prop="username">
          <!-- <el-input :disabled="isEdit" v-model="form.username" /> -->
          <el-input :disabled="isEdit" v-model="form.username" @input="onUsernameInput" :suffix-icon="usernameStatus === 'checking' ? Loading :
            usernameStatus === 'available' ? Check :
              usernameStatus === 'unavailable' ? Close : undefined
            " />
          <div v-if="!isEdit && usernameStatus === 'unavailable'"
            style="color: #f56c6c; font-size: 12px; margin-top: 2px">
            {{ t('user.usernameCheck.unavailable') }}
          </div>
          <div v-if="!isEdit && usernameStatus === 'available'"
            style="color: #67c23a; font-size: 12px; margin-top: 2px">
            {{ t('user.usernameCheck.available') }}
          </div>
        </el-form-item>

        <el-form-item :label="t('user.dialog.nickname')" prop="nickname">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item :label="t('user.dialog.roles')" prop="role_ids">
          <el-select v-model="form.role_ids" multiple multiple-limit="1" collapse-tags collapse-tags-tooltip
            :placeholder="t('user.dialog.rolesPlaceholder')" style="width: 100%">
            <el-option v-for="item in roleOptions" :key="item.id" :label="item.name" :value="item.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('user.dialog.mobile')" prop="mobile">
          <el-input v-model="form.mobile" />
        </el-form-item>

        <el-form-item :label="t('user.dialog.email')" prop="email">
          <el-input v-model="form.email" />
        </el-form-item>

        <el-form-item v-if="!isEdit" :label="t('user.dialog.password')" prop="password">
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>

        <el-form-item :label="t('user.dialog.status')">
          <el-radio-group v-model="form.status">
            <el-radio :value="1">
              {{ t('status.normal') }}
            </el-radio>
            <el-radio :value="0">
              {{ t('status.blocked') }}
            </el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button :icon="Close" @click="dialogVisible = false">
          {{ t('actions.cancel') }}
        </el-button>
        <el-button :icon="DocumentChecked" type="primary" @click="submitForm">
          {{ t('actions.save') }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>
<script setup lang="ts">
import { computed, reactive, ref, onMounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, ElOption } from 'element-plus'
import type { FormRules } from 'element-plus'
import { Plus, Edit, Search, Refresh, Delete, DocumentChecked, Close, MagicStick, Loading, Check } from '@element-plus/icons-vue'
import { getUserList, addUser, updateUser, deleteUser, updateUserResetpwd } from '../../composables/api/user'
import type { UserInfo } from '../../composables/types/user'
import { formatDate } from '../../composables/utils/formatdate'
import { getRoleList } from '../../composables/api/role'
import { checkUsername } from '@/composables/api/user'
// import { usePermission } from '../../composables/usePermission'

const { t } = useI18n({ useScope: 'global' })

defineOptions({
  name: 'User'
})

const formRef = ref()
const dialogVisible = ref(false)
const loading = ref(false)
const submitLoading = ref(false)
// 用户名可用状态
const usernameStatus = ref<'available' | 'unavailable' | 'checking' | ''>('')
let usernameTimer: ReturnType<typeof setTimeout> | null = null

const isEdit = ref(false)
const search = reactive({
  keyword: '',
  status: '' as '' | 0 | 1
})

const pagination = reactive({
  page: 1,
  pageSize: 12
})

const sourceData = ref<UserInfo[]>([])
const defaultForm = () => ({
  id: 0,
  username: '',
  nickname: '',
  mobile: '',
  email: '',
  password: '',
  status: 1 as 0 | 1,
  role_ids: [] as number[],
  avatar:
    'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'
})

const form = reactive(defaultForm())
const rules = computed<FormRules>(() => ({
  username: [
    {
      required: true,
      message: t('user.validation.usernameRequired'),
      trigger: 'blur'
    }, {
      validator: (_: any, value: string, callback: Function) => {
        if (isEdit.value) return callback()
        if (usernameStatus.value === 'unavailable') {
          callback(new Error(t('user.usernameCheck.occupied')))
        } else if (usernameStatus.value === 'checking') {
          callback(new Error(t('user.usernameCheck.checking')))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  nickname: [
    {
      required: true,
      message: t('user.validation.nicknameRequired'),
      trigger: 'blur'
    }
  ],
  mobile: [
    {
      required: true,
      message: t('user.validation.mobileRequired'),
      trigger: 'blur'
    }
  ],
  password: [
    {
      required: true,
      message: t('user.validation.passwordRequired'),
      trigger: 'blur'
    }
  ]
}))
  // email: [
  //   {
  //     required: true,
  //     message: '请输入邮箱',
  //     trigger: 'blur'
  //   }
  // ]

// 搜索过滤
const filteredData = computed(() => {
  return sourceData.value.filter(item => {
    const keywordMatch =
      !search.keyword ||
      item.username.includes(search.keyword) ||
      item.mobile.includes(search.keyword)

    const statusMatch = search.status == null || search.status === '' || item.status === search.status

    return keywordMatch && statusMatch
  })
})

// 分页数据
const tableData = computed(() => {
  const start = (pagination.page - 1) * pagination.pageSize
  const end = start + pagination.pageSize
  return filteredData.value.slice(start, end)
})

// ─── 加载列表 ─────────────────────────────────────────────────
const loadUsers = async () => {
  loading.value = true
  try {
    const res = await getUserList()
    sourceData.value = res.data.list
  } catch (e: any) {
    ElMessage.error(e.message ?? t('user.messages.listFailed'))
  } finally {
    loading.value = false
  }
}
onMounted(() => {
  loadUsers()
  loadRoles()
})
// 搜索
const handleSearch = () => {
  pagination.page = 1
}

// 重置搜索
const resetSearch = () => {
  search.keyword = ''
  search.status = ''
  pagination.page = 1
}

// 新增
const handleAdd = () => {
  isEdit.value = false
  Object.assign(form, defaultForm())
  usernameStatus.value = ''
  dialogVisible.value = true
  nextTick(() => {
    formRef.value?.clearValidate()
  })
}

// 编辑
const handleEdit = (row: any) => {
  isEdit.value = true
  Object.assign(form, row)
  dialogVisible.value = true
  nextTick(() => {
    formRef.value?.clearValidate()
  })
}

const onUsernameInput = (val: string) => {
  if (isEdit.value || !val) {
    usernameStatus.value = ''
    return
  }
  usernameStatus.value = 'checking'
  if (usernameTimer) clearTimeout(usernameTimer)
  usernameTimer = setTimeout(async () => {
    try {
      const res = await checkUsername(val)
      usernameStatus.value = res.data.available ? 'available' : 'unavailable'
    } catch {
      usernameStatus.value = ''
    }
  }, 500)
}

// 提交表单
const submitForm = async () => {
  //await formRef.value.validate()
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  submitLoading.value = true

  try {
    if (isEdit.value) {
      await updateUser(form.id, {
        username: form.username,
        nickname: form.nickname,
        mobile: form.mobile,
        email: form.email,
        status: form.status,
        role_ids: form.role_ids
      })
      // const index = sourceData.value.findIndex(item => item.id === form.id)
      // if (index !== -1) sourceData.value[index] = { ...sourceData.value[index], ...form }
      await loadUsers()
      ElMessage.success(t('user.messages.editSuccess'))
    } else {
      await addUser({
        username: form.username,
        nickname: form.nickname,
        mobile: form.mobile,
        email: form.email,
        password: form.password,
        status: form.status,
        role_ids: form.role_ids
      })
      //sourceData.value.unshift(res.data)
      await loadUsers()  // 重新拉列表
      ElMessage.success(t('user.messages.addSuccess'))
    }
    dialogVisible.value = false
  } catch (e: any) {
    ElMessage.error(e.message ?? t('actions.operationFailed'))
  } finally {
    submitLoading.value = false  // 无论成功失败都要还原
  }
}

// 删除
const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      t('user.messages.deleteConfirm', { username: row.username }),
      t('user.messages.deleteTitle'),
      {
        type: 'warning',
        confirmButtonText: t('actions.confirm'),
        cancelButtonText: t('actions.cancel')
      }
    )
  } catch {
    // 点取消或关闭，正常退出
    return
  }
  await deleteUser(row.id)
  sourceData.value = sourceData.value.filter(
    item => item.id !== row.id
  )

  // 修复分页
  if (
    tableData.value.length === 1 &&
    pagination.page > 1
  ) {
    pagination.page--
  }
  ElMessage.success(t('actions.deleted'))
}

// 重置密码
const handleResetPassword = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      t('user.resetPassword.confirm', { username: row.username }),
      t('user.resetPassword.title'),
      {
        type: 'warning',
        confirmButtonText: t('actions.confirm'),
        cancelButtonText: t('actions.cancel')
      }
    )
  }
  catch {
    return
  }
  const res = await updateUserResetpwd(row.id)
  const temporaryPassword = res.data?.temporary_password
  if (!temporaryPassword) {
    ElMessage.error(t('user.resetPassword.failed'))
    return
  }
  await ElMessageBox.alert(
    t('user.resetPassword.success', { password: temporaryPassword }),
    t('user.resetPassword.title'),
    {
      type: 'warning',
      confirmButtonText: t('actions.confirm'),
      closeOnClickModal: false,
      closeOnPressEscape: false,
    }
  ).catch(() => undefined)
}

const roleOptions = ref<any[]>([])
const loadRoles = async () => {
  try {
    const res = await getRoleList()

    roleOptions.value = res.data.list
  } catch (e) {
    ElMessage.error(t('user.messages.rolesFailed'))
  }
}
</script>

<style scoped>
.user-page {
  /* padding: 10px; */
  height: 100%;
  display: flex;
  flex-direction: column;
  gap: 6px;

  /* padding: 12px; */
  /* background: #f5f7fa; */
  box-sizing: border-box;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 2px 14px 0;
  min-height: 32px;
}

.title {
  font-size: 16px;
  font-weight: 700;
  /* font-weight: 600; */
  color: var(--el-text-color-primary);
}

/* .desc {
  margin-top: 6px;
  font-size: 14px;
  color: #909399;
} */

/* .search-card {
  margin-bottom: 20px;
} */

/* .pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 20px;
} */
.pagination {
   margin-top: 4px;
  height: 56px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 0 14px;
  /* border-top: 1px solid #ebeef5; */
  /* background: #fff; */
}


:deep(.el-table th.el-table__cell) {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-weight: 600;
}

:deep(.el-table td.el-table__cell) {
  padding: 8px 0;
}

:deep(.el-input__wrapper),
:deep(.el-select__wrapper) {
  border-radius: 6px;
}


/* .table-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: #fff;
  border: 1px solid #ebeef5;
  border-radius: 8px;
}
.table-actions {
  display: flex;
  align-items: center;
  gap: 6px;
} */

.table-wrapper {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 12px;
  box-sizing: border-box;
  /* background-color: #fff; */
}

.table-content {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  height: 100%;
}

.table-content :deep(.el-table) {
  height: 100%;
}


/* search panel */
.search-panel {
  display: flex;
  align-items: center;
  justify-content: space-between;

  padding: 14px 16px;

  /* background: #fff; */
  border-radius: 8px;

  box-sizing: border-box;
}

.search-left {
  display: flex;
  align-items: center;
  gap: 20px;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
  /* color: var(--el-text-color-primary); */
  white-space: nowrap;
}

.query-item {
  display: flex;
  align-items: center;
  gap: 10px;
}

.query-label {
  font-size: 14px;
  color: var(--el-text-color-regular);
  white-space: nowrap;
}

.search-right {
  display: flex;
  align-items: center;
  gap: 10px;
}
</style>
