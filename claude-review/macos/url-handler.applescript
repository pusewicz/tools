on open location theURL
	do shell script "export PATH=" & quoted form of "__PATH__" & "; " & quoted form of "__BINARY__" & " --url " & quoted form of theURL & " > /tmp/claude-review-url.log 2>&1 &"
end open location
