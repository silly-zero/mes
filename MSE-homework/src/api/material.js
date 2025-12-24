import request from '../utill/request'

export const getMaterialList = (params) => {
  return request({
    url: '/api/v1/material/materials',
    method: 'get',
    params,
  })
}

export const addMaterial = (data) => {
  return request({
    url: '/api/v1/material/materials',
    method: 'post',
    data,
  })
}

export const updateMaterial = (code, data) => {
  return request({
    url: `/api/v1/material/materials/${code}`,
    method: 'put',
    data,
  })
}

export const deleteMaterial = (code) => {
  return request({
    url: `/api/v1/material/materials/${code}`,
    method: 'delete',
  })
}
