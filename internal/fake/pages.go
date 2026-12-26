package fake

const RootPage = `<!doctype html>
<html>
<head><title>Root Onion</title></head>
<body>
<a href="http://a.onion/">alpha</a>
<a href="http://b.onion/">beta</a>
<a href="http://c.onion/">gamma</a>
<a href="http://example.com/external">offshore</a>
</body>
</html>`

const AlphaPage = `<!doctype html>
<html>
<head><title>Alpha Onion</title></head>
<body>
<a href="http://foo.onion/">back to root</a>
<a href="/local">local page</a>
</body>
</html>`

const BetaPage = `<!doctype html>
<html>
<head><title>Beta Onion</title></head>
<body><p>no links here</p></body>
</html>`

const GammaPage = `<!doctype html>
<html>
<head><title>Gamma Onion</title></head>
<body><p>dead end</p></body>
</html>`

const GoodPage = `<!doctype html>
<html>
<head><title>Good Onion</title></head>
<body><p>up and running</p></body>
</html>`

func Routes() map[string]string {
	return map[string]string{
		"foo.onion":  RootPage,
		"a.onion":    AlphaPage,
		"b.onion":    BetaPage,
		"c.onion":    GammaPage,
		"good.onion": GoodPage,
	}
}
