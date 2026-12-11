import request from '@/utils/request'

const base = '/system/router'

export function routerBootstrap() {
  return request({
    url: `${base}/bootstrap`,
    method: 'get'
  })
}

export function getRouterProfile(id) {
  return request({
    url: `${base}/profile`,
    method: 'get',
    params: { id }
  })
}

export function saveRouterProfile(draftIr) {
  return request({
    url: `${base}/profile/save`,
    method: 'post',
    data: draftIr,
    timeout: 15000
  })
}

export function activateRouterProfile(id) {
  return request({
    url: `${base}/profile/activate`,
    method: 'post',
    data: { id }
  })
}

export function deleteRouterProfile(id) {
  return request({
    url: `${base}/profile/delete`,
    method: 'post',
    data: { id }
  })
}

export function saveRouterNode(node) {
  return request({
    url: `${base}/node/save`,
    method: 'post',
    data: node
  })
}

export function deleteRouterNode(id) {
  return request({
    url: `${base}/node/delete`,
    method: 'post',
    data: { id }
  })
}

export function saveRouterGeoSource(source) {
  return request({
    url: `${base}/geoSource/save`,
    method: 'post',
    data: source
  })
}

export function deleteRouterGeoSource(id) {
  return request({
    url: `${base}/geoSource/delete`,
    method: 'post',
    data: { id }
  })
}

export function syncRouterGeoSource(id) {
  return request({
    url: `${base}/geoSource/sync`,
    method: 'post',
    data: { id },
    timeout: 60000
  })
}

export function searchRouterGeoTags(id, q = '') {
  return request({
    url: `${base}/geoSource/tags`,
    method: 'get',
    params: { id, q },
    silentError: true
  })
}

export function importRouterDae(payload) {
  return request({
    url: `${base}/importDae`,
    method: 'post',
    data: payload,
    timeout: 30000
  })
}

export function previewRouterConfig(payload, extraConfig = {}) {
  return request({
    url: `${base}/preview`,
    method: 'post',
    data: payload,
    timeout: 15000,
    silentError: true,
    ...extraConfig
  })
}

export function simulateRouterFlow(payload) {
  return request({
    url: `${base}/simulate`,
    method: 'post',
    data: payload,
    timeout: 15000,
    silentError: true
  })
}
