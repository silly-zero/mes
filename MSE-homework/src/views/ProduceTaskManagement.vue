<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  createProduceTask,
  getProduceTaskList,
  deleteProduceTask,
  assignProduceTask,
  finishProduceTask,
} from '../api/produce'
import { getMaterialList } from '../api/material'

const loading = ref(false)
const tableData = ref([])
const total = ref(0)

const queryParams = reactive({
  page: 1,
  pageSize: 10,
  materialName: '',
  status: '',
  shiftType: '',
})

const statusOptions = [
  { label: '进行中', value: 1 },
  { label: '已完成', value: 2 },
]

const shiftOptions = [
  { label: '早班', value: 1 },
  { label: '中班', value: 2 },
  { label: '晚班', value: 3 },
]

const materialOptions = ref([])

// 创建任务对话框
const createDialogVisible = ref(false)
const createFormRef = ref(null)
const createForm = reactive({
  taskNo: '',
  materialCode: '',
  planQuantity: 1,
})
const createRules = {
  taskNo: [{ required: true, message: '请输入任务编号', trigger: 'blur' }],
  materialCode: [{ required: true, message: '请选择物料', trigger: 'change' }],
  planQuantity: [
    { required: true, message: '请输入计划数量', trigger: 'blur' },
    { type: 'number', message: '数量必须为数字', trigger: 'blur' },
  ],
}

// 指派任务对话框
const assignDialogVisible = ref(false)
const currentTaskId = ref(null)
const assignFormRef = ref(null)
const assignForm = reactive({
  shiftType: '',
  startTime: '',
})
const assignRules = {
  shiftType: [{ required: true, message: '请选择班次', trigger: 'change' }],
  startTime: [{ required: true, message: '请选择开始时间', trigger: 'change' }],
}

// 结束任务对话框
const finishDialogVisible = ref(false)
const finishFormRef = ref(null)
const finishForm = reactive({
  endTime: '',
})
const finishRules = {
  endTime: [{ required: true, message: '请选择结束时间', trigger: 'change' }],
}

function formatDateTime(date) {
  if (!date) return ''
  const d = new Date(date)
  const pad = (n) => String(n).padStart(2, '0')
  const yyyy = d.getFullYear()
  const MM = pad(d.getMonth() + 1)
  const dd = pad(d.getDate())
  const HH = pad(d.getHours())
  const mm = pad(d.getMinutes())
  const ss = pad(d.getSeconds())
  return `${yyyy}-${MM}-${dd} ${HH}:${mm}:${ss}`
}

function genTaskNo() {
  const d = new Date()
  const pad = (n) => String(n).padStart(2, '0')
  const yyyy = d.getFullYear()
  const MM = pad(d.getMonth() + 1)
  const dd = pad(d.getDate())
  const rand = Math.floor(Math.random() * 900) + 100
  return `T${yyyy}${MM}${dd}-${rand}`
}

const getList = async () => {
  loading.value = true
  try {
    const res = await getProduceTaskList(queryParams)
    tableData.value = res.data.tasks
    total.value = res.data.total
  } catch (error) {
    console.error('获取任务列表失败', error)
    // 模拟数据
    // tableData.value = [
    //   {
    //     id: 1,
    //     taskNo: 'T20251129-001',
    //     materialName: '主板',
    //     materialCode: 'M003',
    //     materialSpec: 'ATX 2.0',
    //     unitPrice: 1200,
    //     planQuantity: 100,
    //     status: 1,
    //     shiftType: 1,
    //     startTime: '2025-11-29 08:00:00',
    //     endTime: '',
    //   },
    //   {
    //     id: 2,
    //     taskNo: 'T20251129-002',
    //     materialName: '螺丝',
    //     materialCode: 'M002',
    //     materialSpec: 'M3×10mm',
    //     unitPrice: 0.08,
    //     planQuantity: 1000,
    //     status: 2,
    //     shiftType: 2,
    //     startTime: '2025-11-29 13:00:00',
    //     endTime: '2025-11-29 17:30:00',
    //   },
    // ]
    total.value = tableData.value.length
  } finally {
    loading.value = false
  }
}

const getMaterials = async () => {
  try {
    const res = await getMaterialList()
    materialOptions.value = res.data.materials.map((item) => ({
      label: `${item.name} (${item.code})`,
      value: item.code,
    }))
  } catch (error) {
    console.error('获取物料失败', error)
    // materialOptions.value = [
    //   { label: '主板 (M003)', value: 'M003' },
    //   { label: '螺丝 (M002)', value: 'M002' },
    //   { label: '钢板 (M001)', value: 'M001' },
    // ]
  }
}

const handleSearch = () => {
  queryParams.page = 1
  getList()
}

const resetSearch = () => {
  queryParams.materialName = ''
  queryParams.status = ''
  queryParams.shiftType = ''
  handleSearch()
}

const openCreate = () => {
  createDialogVisible.value = true
  if (createFormRef.value) createFormRef.value.resetFields()
  createForm.taskNo = genTaskNo()
  createForm.materialCode = ''
  createForm.planQuantity = 1
}

const submitCreate = async () => {
  if (!createFormRef.value) return
  await createFormRef.value.validate(async (valid) => {
    if (!valid) return
    try {
      await createProduceTask(createForm)
      ElMessage.success('创建成功')
      createDialogVisible.value = false
      getList()
    } catch (error) {
      ElMessage.error(error?.response?.data?.msg || '创建失败')
    }
  })
}

const handleAssign = (row) => {
  currentTaskId.value = row.id
  assignDialogVisible.value = true
  if (assignFormRef.value) assignFormRef.value.resetFields()
  assignForm.shiftType = row.shiftType || ''
  assignForm.startTime = row.startTime ? new Date(row.startTime) : ''
}

const submitAssign = async () => {
  if (!assignFormRef.value || !currentTaskId.value) return
  await assignFormRef.value.validate(async (valid) => {
    if (!valid) return
    const payload = {
      shiftType: assignForm.shiftType,
      startTime: formatDateTime(assignForm.startTime),
    }
    try {
      await assignProduceTask(currentTaskId.value, payload)
      ElMessage.success('指派成功')
      assignDialogVisible.value = false
      getList()
    } catch (error) {
      ElMessage.error(error?.response?.data?.msg || '指派失败')
    }
  })
}

const handleFinish = (row) => {
  currentTaskId.value = row.id
  finishDialogVisible.value = true
  if (finishFormRef.value) finishFormRef.value.resetFields()
  finishForm.endTime = row.endTime ? new Date(row.endTime) : ''
}

const submitFinish = async () => {
  if (!finishFormRef.value || !currentTaskId.value) return
  await finishFormRef.value.validate(async (valid) => {
    if (!valid) return
    const payload = { endTime: formatDateTime(finishForm.endTime) }
    try {
      await finishProduceTask(currentTaskId.value, payload)
      ElMessage.success('结束成功')
      finishDialogVisible.value = false
      getList()
    } catch (error) {
      ElMessage.error(error?.response?.data?.msg || '结束失败')
    }
  })
}

const handleDelete = (row) => {
  ElMessageBox.confirm(`确认删除任务 ${row.taskNo} 吗？`, '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })
    .then(async () => {
      try {
        await deleteProduceTask(row.id)
        ElMessage.success('删除成功')
        getList()
      } catch (error) {
        ElMessage.error(error?.response?.data?.msg || '删除失败')
      }
    })
    .catch(() => {
      ElMessage.info('已取消删除')
    })
}

onMounted(() => {
  getMaterials()
  getList()
})
</script>

<template>
  <div class="app-container">
    <el-card class="search-card">
      <el-form :model="queryParams" :inline="true">
        <el-form-item label="物料名称" prop="materialName">
          <el-input v-model="queryParams.materialName" placeholder="请输入物料名称" clearable />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-select
            v-model="queryParams.status"
            placeholder="请选择状态"
            clearable
            style="width: 160px"
          >
            <el-option
              v-for="item in statusOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="班次" prop="shiftType">
          <el-select
            v-model="queryParams.shiftType"
            placeholder="请选择班次"
            clearable
            style="width: 160px"
          >
            <el-option
              v-for="item in shiftOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>生产任务列表</span>
          <el-button type="primary" @click="openCreate">新增任务</el-button>
        </div>
      </template>
      <el-table v-loading="loading" :data="tableData" border style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="taskNo" label="任务编号" width="160" />
        <el-table-column label="物料" width="160">
          <template #default="scope">
            {{ scope.row.materialName }} ({{ scope.row.materialCode }})
          </template>
        </el-table-column>
        <el-table-column prop="materialSpec" label="规格" width="160" />
        <el-table-column prop="unitPrice" label="单价" width="120" />
        <el-table-column prop="planQuantity" label="计划数量" width="120" />
        <el-table-column label="状态" width="120">
          <template #default="scope">
            <el-tag :type="scope.row.status === 2 ? 'success' : 'warning'">
              {{ scope.row.status === 2 ? '已完成' : '进行中' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="班次" width="120">
          <template #default="scope">
            {{ { 1: '早班', 2: '中班', 3: '晚班' }[scope.row.shiftType] || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="startTime" label="开始时间" width="180" />
        <el-table-column prop="endTime" label="结束时间" width="180" />
        <el-table-column label="操作" fixed="right" width="160">
          <template #default="scope">
            <el-button
              link
              type="primary"
              @click="handleAssign(scope.row)"
              :disabled="scope.row.status === 2"
              >指派</el-button
            >
            <el-button
              link
              type="success"
              @click="handleFinish(scope.row)"
              :disabled="scope.row.status === 2"
              >结束</el-button
            >
            <el-button link type="danger" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="queryParams.page"
          v-model:page-size="queryParams.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="
            (val) => {
              queryParams.pageSize = val
              queryParams.page = 1
              getList()
            }
          "
          @current-change="
            (val) => {
              queryParams.page = val
              getList()
            }
          "
        />
      </div>
    </el-card>

    <!-- 新增任务 -->
    <el-dialog v-model="createDialogVisible" title="新增生产任务" width="500px" append-to-body>
      <el-form ref="createFormRef" :model="createForm" :rules="createRules" label-width="100px">
        <el-form-item label="任务编号" prop="taskNo">
          <el-input v-model="createForm.taskNo" placeholder="请输入任务编号" />
        </el-form-item>
        <el-form-item label="物料" prop="materialCode">
          <el-select v-model="createForm.materialCode" placeholder="请选择物料" filterable>
            <el-option
              v-for="item in materialOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="计划数量" prop="planQuantity">
          <el-input-number v-model="createForm.planQuantity" :min="1" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="createDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitCreate">确定</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 指派任务 -->
    <el-dialog v-model="assignDialogVisible" title="指派任务" width="500px" append-to-body>
      <el-form ref="assignFormRef" :model="assignForm" :rules="assignRules" label-width="100px">
        <el-form-item label="班次" prop="shiftType">
          <el-select v-model="assignForm.shiftType" placeholder="请选择班次">
            <el-option
              v-for="item in shiftOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="开始时间" prop="startTime">
          <el-date-picker
            v-model="assignForm.startTime"
            type="datetime"
            placeholder="选择开始时间"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="assignDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitAssign">确定</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 结束任务 -->
    <el-dialog v-model="finishDialogVisible" title="结束任务" width="500px" append-to-body>
      <el-form ref="finishFormRef" :model="finishForm" :rules="finishRules" label-width="100px">
        <el-form-item label="结束时间" prop="endTime">
          <el-date-picker v-model="finishForm.endTime" type="datetime" placeholder="选择结束时间" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="finishDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitFinish">确定</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.app-container {
  padding: 20px;
}

.search-card {
  margin-bottom: 20px;
}

.table-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination-container {
  margin-top: 20px;
  text-align: right;
}
</style>
