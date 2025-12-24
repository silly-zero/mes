<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getMaterialList, addMaterial, updateMaterial, deleteMaterial } from '../api/material'

// 表格数据
const tableData = ref([])
const loading = ref(false)
const total = ref(0)

// 分页参数
const queryParams = reactive({
  page: 1,
  pageSize: 5,
  name: '',
  materialType: '',
  supplierName: '',
})

// 物料类型选项
const materialTypeOptions = [
  { label: '原料', value: '原料' },
  { label: '半成品', value: '半成品' },
  { label: '成品', value: '成品' },
]

// 表单对话框
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref(null)
const form = reactive({
  code: '',
  name: '',
  spec: '',
  materialType: '',
  unit: '',
  stockQuantity: 0,
  price: 0,
  supplierName: '',
})
const rules = {
  code: [{ required: true, message: '请输入物料编码', trigger: 'blur' }],
  name: [{ required: true, message: '请输入物料名称', trigger: 'blur' }],
  materialType: [{ required: true, message: '请选择物料类型', trigger: 'change' }],
  unit: [{ required: true, message: '请输入单位', trigger: 'blur' }],
  stockQuantity: [
    { required: true, message: '请输入库存数量', trigger: 'blur' },
    { type: 'number', message: '库存数量必须为数字', trigger: 'blur' },
  ],
  price: [
    { required: true, message: '请输入单价', trigger: 'blur' },
    { type: 'number', message: '单价必须为数字', trigger: 'blur' },
  ],
  supplierName: [{ required: true, message: '请输入供应商', trigger: 'blur' }],
}

// 获取物料列表
const getList = async () => {
  loading.value = true
  try {
    console.log(queryParams)
    const res = await getMaterialList(queryParams)
    console.log(res)
    tableData.value = res.data.materials
    total.value = res.data.total
  } catch (error) {
    console.error('获取物料列表失败', error)
  } finally {
    loading.value = false
  }
}

// 搜索
const handleSearch = () => {
  queryParams.page = 1
  getList()
}

// 重置搜索
const resetSearch = () => {
  queryParams.name = ''
  queryParams.materialType = ''
  queryParams.supplierName = ''
  handleSearch()
}

// 打开新增对话框
const handleAdd = () => {
  resetForm()
  dialogTitle.value = '新增物料'
  dialogVisible.value = true
}

// 打开编辑对话框
const handleEdit = (row) => {
  resetForm()
  dialogTitle.value = '编辑物料'
  Object.keys(form).forEach((key) => {
    form[key] = row[key]
  })
  dialogVisible.value = true
}

// 提交表单
const submitForm = async () => {
  if (!formRef.value) return

  await formRef.value.validate(async (valid) => {
    if (valid) {
      try {
        if (dialogTitle.value === '新增物料') {
          await addMaterial(form)
          ElMessage.success('新增成功')
    } else {
          const { code, ...formData } = form
          await updateMaterial(code, formData)
          ElMessage.success('修改成功')
        }
        dialogVisible.value = false
        getList()
      } catch (error) {
        ElMessage.error(error?.response?.data?.msg || '操作失败')
      }
    }
  })
}

// 删除物料
const handleDelete = (row) => {
  ElMessageBox.confirm(`确认删除物料 ${row.name} 吗?`, '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })
    .then(async () => {
      try {
        await deleteMaterial(row.code)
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

// 重置表单
const resetForm = () => {
  if (formRef.value) {
    formRef.value.resetFields()
  }
  Object.keys(form).forEach((key) => {
    if (typeof form[key] === 'string') {
      form[key] = ''
    } else if (typeof form[key] === 'number') {
      form[key] = 0
    }
  })
}

// 页码变化
const handleCurrentChange = (val) => {
  queryParams.page = val
  getList()
}

// 每页条数变化
const handleSizeChange = (val) => {
  queryParams.pageSize = val
  queryParams.page = 1
  getList()
}

onMounted(() => {
  getList()
})
</script>

<template>
  <div class="app-container">
    <el-card class="search-card">
      <el-form :model="queryParams" ref="queryForm" :inline="true">
        <el-form-item label="物料名称" prop="name">
          <el-input v-model="queryParams.name" placeholder="请输入物料名称" clearable />
        </el-form-item>
        <el-form-item label="物料类型" prop="materialType">
          <el-select
            v-model="queryParams.materialType"
            placeholder="请选择物料类型"
            style="width: 200px"
            clearable
          >
            <el-option
              v-for="item in materialTypeOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="供应商" prop="supplierName">
          <el-input v-model="queryParams.supplierName" placeholder="请输入供应商名称" clearable />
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
          <span>物料列表</span>
          <el-button type="primary" @click="handleAdd">新增物料</el-button>
        </div>
      </template>

      <el-table v-loading="loading" :data="tableData" border style="width: 100%">
        <el-table-column prop="code" label="物料编码" width="180" />
        <el-table-column prop="name" label="物料名称" width="150" />
        <el-table-column prop="spec" label="规格型号" width="160" />
        <el-table-column prop="materialType" label="物料类型" width="100" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="stockQuantity" label="库存数量" width="110" />
        <el-table-column prop="price" label="单价(分)" width="100">
          <template #default="scope">
            {{ scope.row.price.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="supplierName" label="供应商" width="190" />
        <el-table-column label="操作" fixed="right">
          <template #default="scope">
            <el-button link type="primary" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button link type="danger" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="queryParams.page"
          v-model:page-size="queryParams.pageSize"
          :page-sizes="[5, 10, 20, 50]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 新增/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="500px" append-to-body>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="物料编码" prop="code">
          <el-input
            v-model="form.code"
            placeholder="请输入物料编码"
            :disabled="dialogTitle === '编辑物料'"
          />
        </el-form-item>
        <el-form-item label="物料名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入物料名称" />
        </el-form-item>
        <el-form-item label="规格型号" prop="spec">
          <el-input v-model="form.spec" placeholder="请输入规格型号" />
        </el-form-item>
        <el-form-item label="物料类型" prop="materialType">
          <el-select v-model="form.materialType" placeholder="请选择物料类型">
            <el-option
              v-for="item in materialTypeOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="单位" prop="unit">
          <el-input v-model="form.unit" placeholder="请输入单位" />
        </el-form-item>
        <el-form-item label="库存数量" prop="stockQuantity">
          <el-input-number v-model="form.stockQuantity" :min="0" />
        </el-form-item>
        <el-form-item label="单价(分)" prop="price">
          <el-input-number v-model="form.price" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="供应商" prop="supplierName">
          <el-input v-model="form.supplierName" placeholder="请输入供应商名称" clearable />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm">确定</el-button>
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
