# ascii-art-web
this project about representing ascii art program running in the web browser instead of the terminal.

## The difference btween terminal version and web version

In terminal is go run . 
In web you open web browser type "Hello" and click Generate. output in both will be "Hello".

## Listens from ascii-art-web
 1. it taught me how to start a server that listens for requests from broswer
 2. i understood the HTTP methods which are:
 GET = browser asks for a page while 
 POST = browser sends form data
 3. the HTML templates how Go pass data to HTML usin {{.Result}}
 4. form handling = how to read what user typed using r.FormValue()
 5. how to connect all of them, connecting existing ascii art logic with a web interface


 ### my project structure
 Ascii-Art-Web
 banners
    :
    standard.txt 
    :
    :shadow.txt 
    :
    :thinkertoy
 Templates
    :
    index.html
 main.go 
 ascii.go
 go mod
 README.md


 ### SUMMARY
 Ascii-Art-Web takes my terminal ascii art program and puts it on a webpage so someone with a browser can use it without knowing Go or the terminal.

 ### libraries
 i used Go libraries

 ### imports
 os-operating system
 strings
 fmt
 net/http
 text/templates
 