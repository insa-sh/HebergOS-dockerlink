package consts

const NGINX_TEMPLATE string = `
server {
	server_name %s.%s;
	location / {
		proxy_pass http://localhost:%v;
	}

    listen 80;
}
server {
	server_name ssh.%s.%s;
        location / {
                proxy_pass http://localhost:%v;
        }

    listen 80;
}
`
