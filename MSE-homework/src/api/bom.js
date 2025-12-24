import request from '../utill/request'

//查询bom条目列表
export const getBomList = (params) => {
  return request({
    url: '/api/v1/material/boms',
    method: 'get',
    params,
  })
}

//创建bom条目
export const addBom = (data) => {
  return request({
    url: '/api/v1/material/bom',
    method: 'post',
    data,
  })
}
//更新bom条目
export const updateBom = (data) => {
  return request({
    url: `/api/v1/material/bom`,
    method: 'post',
    data,
  })
}
//获取一个父物料的bom清单
export const getBomTree = (parentCode) => {
  return request({
    url: `/api/v1/material/bom/${parentCode}`,
    method: 'get',
  })
}

//删除bom条目
export const deleteBom = (parentCode, childCode) => {
  return request({
    url: `/api/v1/material/bom/${parentCode}/${childCode}`,
    method: 'delete',
  })
}
