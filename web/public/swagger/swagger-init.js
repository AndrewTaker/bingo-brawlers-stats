window.onload = function () {
	window.ui = SwaggerUIBundle({
		url: '/api/v1/spec',
		dom_id: '#swagger-ui',
		deepLinking: true,
	})
}
