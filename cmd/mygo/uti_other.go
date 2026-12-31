//go:build !darwin

package main

import "strings"

// Linux has no LaunchServices database. Use the common system document
// types and let iosDocumentTypes declare the rest from the app's config.
func systemTypeForExtension(ext string) string {
	switch strings.ToLower(ext) {
	case "md", "markdown":
		return "net.daringfireball.markdown"
	case "txt":
		return "public.plain-text"
	case "json":
		return "public.json"
	case "csv":
		return "public.comma-separated-values-text"
	case "xml":
		return "public.xml"
	case "htm", "html":
		return "public.html"
	case "pdf":
		return "com.adobe.pdf"
	case "jpg", "jpeg":
		return "public.jpeg"
	case "png":
		return "public.png"
	case "gif":
		return "com.compuserve.gif"
	case "svg":
		return "public.svg-image"
	case "zip":
		return "public.zip-archive"
	}
	return ""
}
