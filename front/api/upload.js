// api/upload.js
import { post } from '@/utils/request.js'
export default {
  file: (data) => post('/uploadcenter/v1/upload/file', data),
}