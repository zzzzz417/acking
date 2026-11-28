


```mermaid
sequenceDiagram
    actor user as 用户
    participant cf as 子站前端
    participant login as 中心登录前端
    participant cb as 子站后端

    participant identity
    participant iredis@{ "type": "database" } as identity-redis
    participant imysql@{ "type": "database" } as identity-mysql


    %% destroy login
    
    
    user->>user: 正常登录
    
    cf->>+login:带参跳转(client_id, redirect_url, state)
    login->>+identity:POST(email, password, client_id)
    
    identity->>+imysql:find user
    imysql-->>identity:user
    identity->>imysql:find client
    imysql-->>-identity:client
    
    identity->>identity: access_token 为 JWT, auth_code 和<br/> refresh_token 和 session 都为随机串
    
    
    identity->>iredis:  原子操作, 如果存在则返回值, 不存在则 i =  user.tokens_version, SET KEY identity://tokens_version://{user_id} value i EX max(timeout)
    identity->>+iredis: SET KEY identity://session://hash({session}) value (version) EX time
    identity->>iredis:SET<br/>KEY identity://auth_code://{auth_code} value(client_id, user_id,<br/> redirect_uri, access_token_expire_sec, refresh_token_expire_sec, version)<br/>EX time
    iredis-->>-identity:Return OK
    
    identity-->>login:授权码 (auth_code)
    
    identity-->>-login:Set Cookie写入 session
    
    
    login-->>-cf:3XX to redirect_url(auth_code, state)
    
    cf->>+cb:POST (auth_code)
    cb->>+identity: POST/RPC (auth_code, client_id, client_secret)
    
    
    identity->>+iredis:GETDEL KEY identity://auth_code://{auth_code}
    
    iredis-->>identity: Return values
    identity->>identity:check then gen access_token(RS256 with secret), refresh_token
    identity->>iredis: SET KEY identity://refresh_token://hash({refresh_token}) value(client_id, user_id, version) EX refresh_token_expire_sec
    
    
    
    iredis-->>-identity: Return OK
    identity-->>-cb:Return access_token, refresh_token, user_id
    
    cb-->>cf:Return access_token, user_id
    
    cb-->>-cf:Set Cookie写入refresh_token
    
    
    user->>user: 调用权限接口
    
    
    cf->>+cb: API(access_token)
    
    cb->>cb:RS256 public 验证
    
    cb-->>-cf:Return API response
    
    
    user->>user: 刷新 token
    cf->>cf:发现权限接口401
    
    cf->>+cb: API cookie(refresh_token)
    
    cb->>+identity: verify POST/RPC (client_id, client_secret, refresh_token)
    identity->>+iredis:GET identity://refresh_token://hash({refresh_token})
    iredis-->>-identity: Return values
    identity->>+iredis:GET identity://tokens_version://{user_id}
    iredis-->>-identity: Return values
    identity->>identity:校验并签名
    
    identity-->>-cb: Return access_token
    cb-->>-cf:Response access_token

```