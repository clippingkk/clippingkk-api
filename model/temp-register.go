package model

const registerSuccessTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>注册成功啦~</title>
    <style>
        body {
            margin: 0;
            font-family: Lato,"Microsoft Jhenghei","Hiragino Sans GB","Microsoft YaHei",sans-serif;
        }
        .container {
            padding: .5rem;
            box-sizing: border-box;
            background: linear-gradient(#eeffff, #bbffff);
        }
        .grey {
            color: #9e9e9e;
        }
        .small {
            font-size: 1.1rem;
        }
        .h3 {
            font-size: 1.7rem;
            margin: 0;
        }
        .h5 {
            font-size: 1rem;
            margin: 0;
        }
        .real-small {
            font-size: .7rem;
        }
    </style>
</head>
<body>
    <div class="container">
        <h3 class="h3">请点击下面的链接完成注册 / <small class="grey small">Please click on the link below to complete the registration</small></h3>
        <section>
            <a href="{{.}}">{{.}}</a>
            <section class="grey">
                <h5 class="h5">如果不能点击，请复制下面链接进入 / <small class="real-small">If you can't click, please copy the link below to enter</small> </h5>
                <span>{{.}}</span>
            </section>
        </section>
    </div>
</body>
</html>
`
