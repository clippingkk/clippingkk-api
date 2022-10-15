

## 用户邮箱登录流程

otp: One Time Passcode


```mermaid
sequenceDiagram
    user ->> fe: try email login
    fe ->> API: POST /api/captcha
    API -->> fe: captchaID
    fe ->> API: GET /api/captcha/:id/image
    API -->> fe: image stream
    fe -->> user: render
    user ->> fe: user input
    fe ->> API: MUTATION sendOneTimePasscode(captchaId, text)
    API ->> mail: mail.send(email, otp)
    mail -->> API: done
    API -->> fe: done
    fe ->> fe: user input
    fe ->> API: signup(email, pwd, otp)
    API -->> fe: done
```