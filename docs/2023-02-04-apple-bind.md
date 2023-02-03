## Bind with Apple

will apply to the sign in with apple flow

```mermaid
sequenceDiagram
    fe ->> api: login by metamask/apple
    api ->> db: if exist
    alt has
        db -->> api: exist
        api -->> fe: user info with token
    else 
        db ->> api: isNewFlow
        api ->> fe: auth ticket
        fe ->> user: bind or create
        alt create
            fe ->> api: create with ticket
            api ->> fe: userinfo with token
        else bind
            fe ->> api: bind
            api ->> db: find the existing user
            db ->> api: existing user
            api ->> db: bind with existing one
            db ->> api: ok
            api ->> fe: user with info
        end
    end
```