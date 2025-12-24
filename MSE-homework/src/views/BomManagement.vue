<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getBomList, addBom, updateBom, getBomTree, deleteBom } from '../api/bom'
import { getMaterialList } from '../api/material'

// 表格数据
const tableData = ref([])
const loading = ref(false)
const total = ref(0)

// 分页参数
const queryParams = reactive({
  page: 1,
  pageSize: 10,
  parentName: '',
  status: '',
})

// 状态选项
const statusOptions = [
  { label: '启用', value: 1 },
  { label: '禁用', value: 0 },
]

// 物料选项
const materialOptions = ref([])

// 表单对话框
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref(null)
const form = reactive({
  parentMaterialCode: '',
  childMaterialCode: '',
  quantity: 1,
  status: 1,
})
const rules = {
  parentName: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  parentMaterialCode: [{ required: true, message: '请选择父物料', trigger: 'change' }],
  childMaterialCode: [{ required: true, message: '请选择子物料', trigger: 'change' }],
  quantity: [
    { required: true, message: '请输入用量', trigger: 'blur' },
    { type: 'number', message: '用量必须为数字', trigger: 'blur' },
  ],
  status: [{ required: true, message: '请选择状态', trigger: 'change' }],
}

// BOM树形结构对话框
const treeDialogVisible = ref(false)
const currentProduct = ref('')
const treeData = ref([])

// 获取BOM列表
const getList = async () => {
  loading.value = true
  try {
    const res = await getBomList(queryParams)
    tableData.value = res.data.entries
    total.value = res.data.total
  } catch (error) {
    console.error('获取BOM列表失败', error)
  } finally {
    loading.value = false
  }
}

// 获取物料列表
const getMaterials = async () => {
  try {
    const res = await getMaterialList()
    materialOptions.value = res.data.materials.map((item) => ({
      label: `${item.name} (${item.code})`,
      value: item.code,
    }))
  } catch (error) {
    console.error('获取物料列表失败', error)
    // 模拟数据
    materialOptions.value = [
      { label: '主板 (M003)', value: 'M003' },
      { label: '钢板 (M001)', value: 'M001' },
      { label: '螺丝 (M002)', value: 'M002' },
    ]
  }
}

// 搜索
const handleSearch = () => {
  queryParams.page = 1
  getList()
}

// 重置搜索
const resetSearch = () => {
  queryParams.parentName = ''
  queryParams.status = ''
  handleSearch()
}

// 打开新增对话框
const handleAdd = () => {
  resetForm()
  dialogTitle.value = '新增BOM'
  dialogVisible.value = true
}

// 打开编辑对话框
const handleEdit = (row) => {
  resetForm()
  dialogTitle.value = '编辑BOM'
  Object.keys(form).forEach((key) => {
    if (key in row) {
      form[key] = row[key]
    }
  })
  dialogVisible.value = true
}

// 提交表单
const submitForm = async () => {
  if (!formRef.value) return

  await formRef.value.validate(async (valid) => {
    if (valid) {
      try {
        if (dialogTitle.value === '新增BOM') {
          await addBom(form)
          ElMessage.success('新增成功')
        } else {
          await updateBom(form)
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

// 查看BOM树形结构
const handleViewTree = async (row) => {
  currentProduct.value = row.parentMaterialName
  treeDialogVisible.value = true
  try {
    const res = await getBomTree(row.parentMaterialCode)
    // 将平铺的数据转换为树形结构
    const entries = res.data.entries || []
    const treeNodes = entries.map((item) => ({
      id: item.id,
      label: `${item.childMaterialName} (${item.childMaterialCode}) x${item.quantity}`,
      materialCode: item.childMaterialCode,
      isLeaf: false,
      children: [],
      loaded: false,
    }))

    treeData.value = [
      {
        id: 'root',
        label: `${row.parentMaterialName} (${row.parentMaterialCode})`,
        children: treeNodes,
      },
    ]
  } catch (error) {
    console.error('获取BOM树形结构失败', error)
  }
}

// 处理节点点击，加载子节点
const handleNodeClick = async (node) => {
  // 如果是根节点或已加载过子节点，则不处理
  if (node.id === 'root' || node.loaded) {
    return
  }

  try {
    // 加载该节点的子BOM结构
    const res = await getBomTree(node.materialCode)
    const entries = res.data.entries || []

    // 如果有子节点数据
    if (entries.length > 0) {
      // 构建子节点
      const childNodes = entries.map((item) => ({
        id: item.id,
        label: `${item.childMaterialName} (${item.childMaterialCode}) x${item.quantity}`,
        materialCode: item.childMaterialCode,
        isLeaf: false,
        children: [],
        loaded: false,
      }))

      // 更新当前节点的子节点
      node.children = childNodes
      node.loaded = true

      // 强制更新树
      treeData.value = [...treeData.value]
    } else {
      // 没有子节点，标记为叶子节点
      node.isLeaf = true
      node.loaded = true
      treeData.value = [...treeData.value]
    }
  } catch (error) {
    console.error('加载子节点失败', error)
    ElMessage.error('加载子节点失败')
  }
}

// 删除BOM
const handleDelete = (row) => {
  ElMessageBox.confirm(`确认删除该BOM记录吗？`, '警告', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })
    .then(async () => {
      try {
        await deleteBom(row.parentMaterialCode, row.childMaterialCode)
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
      // form[key] = key === 'status' ? '启用' : ''
    } else if (typeof form[key] === 'number') {
      form[key] = key === 'quantity' ? 1 : 0
    }
  })
  form.status = 1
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
  getMaterials()
})
</script>

<template>
  <div class="app-container">
    <el-card class="search-card">
      <el-form :model="queryParams" ref="queryForm" :inline="true">
        <el-form-item label="产品名称" prop="parentName">
          <el-input v-model="queryParams.parentName" placeholder="请输入产品名称" clearable />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-select
            v-model="queryParams.status"
            placeholder="请选择状态"
            style="width: 180px"
            clearable
          >
            <el-option
              v-for="item in statusOptions"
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
          <span>BOM列表</span>
          <el-button type="primary" @click="handleAdd">新增BOM</el-button>
        </div>
      </template>

      <el-table v-loading="loading" :data="tableData" border style="width: 100%">
        <el-table-column prop="id" label="BOM编码" width="100" />

        <el-table-column prop="parentName" label="产品名称" width="300">
          <template #default="scope">
            {{ scope.row.parentMaterialName }} ({{ scope.row.parentMaterialCode }})
          </template>
        </el-table-column>
        <el-table-column prop="childMaterialName" label="子物料" width="300">
          <template #default="scope">
            {{ scope.row.childMaterialName }} ({{ scope.row.childMaterialCode }})
          </template>
        </el-table-column>
        <el-table-column prop="quantity" label="用量" width="120" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 1 ? 'success' : 'danger'">
              {{ scope.row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right">
          <template #default="scope">
            <el-button link type="primary" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button link type="primary" @click="handleViewTree(scope.row)">查看结构</el-button>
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
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 新增/编辑对话框 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="500px" append-to-body>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <!-- <el-form-item label="产品名称" prop="parentName">
          <el-input v-model="form.parentName" placeholder="请输入产品名称" />
        </el-form-item> -->
        <el-form-item label="父物料" prop="parentMaterialCode">
          <el-select
            :disabled="dialogTitle === '编辑BOM'"
            v-model="form.parentMaterialCode"
            placeholder="请选择父物料"
            filterable
          >
            <el-option
              v-for="item in materialOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="子物料" prop="childMaterialCode">
          <el-select
            :disabled="dialogTitle === '编辑BOM'"
            v-model="form.childMaterialCode"
            placeholder="请选择子物料"
            filterable
          >
            <el-option
              v-for="item in materialOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="用量" prop="quantity">
          <el-input-number v-model="form.quantity" :min="1" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-select v-model="form.status" placeholder="请选择状态">
            <el-option
              v-for="item in statusOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm">确定</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- BOM树形结构对话框 -->
    <el-dialog
      v-model="treeDialogVisible"
      :title="`${currentProduct} - BOM结构`"
      width="600px"
      append-to-body
    >
      <el-tree
        :data="treeData"
        default-expand-all
        node-key="id"
        :props="{ children: 'children', label: 'label' }"
        @node-click="handleNodeClick"
      />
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
