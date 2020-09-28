package handler

// code 获取微信 openid
// 根据 openid 获取 有无 external_account
//     有 - users 表拿用户数据
//     无 - 创建 external_account
//          创建 users 一条记录
//          绑定 external_account 与 users 的关系
//
// 这里有个问题是已有 email 账户的用户在小程序中重新登陆是有两个账户的。需要在 bind 中删掉一个账户，并修复数据

// email + pwd 登陆
// openid 获取 external 账户
//                         由于微信登陆账户只读，所以不存在更新 clippings
// 更新 external_account 指向已有账户
// 删除旧的 user
