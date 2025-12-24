import request from '../utill/request'
//生产任务管理

//创建生产任务
export const createProduceTask = (data) => {
  return request({
    url: '/api/v1/production/tasks',
    method: 'post',
    data,
  })
}
//查询任务列表
export const getProduceTaskList = (params) => {
  const cleaned = {}
  Object.entries(params || {}).forEach(([k, v]) => {
    if (v === '' || v === undefined || v === null) return
    cleaned[k] = v
  })
  return request({
    url: '/api/v1/production/tasks',
    method: 'get',
    params: cleaned,
  })
}
//删除任务
export const deleteProduceTask = (id) => {
  return request({
    url: `/api/v1/production/tasks/${id}`,
    method: 'delete',
  })
}
//指派任务 (设置班次和开始时间)
export const assignProduceTask = (id, data) => {
  return request({
    url: `/api/v1/production/tasks/${id}/assign`,
    method: 'put',
    data,
  })
}
//结束任务(设置结束时间)
export const finishProduceTask = (id, data) => {
  return request({
    url: `/api/v1/production/tasks/${id}/finish`,
    method: 'put',
    data,
  })
}
