docker run --rm -v "$PWS":src -w /src vektra/mockery:v2.53.3 \
--name=HTTPClient \
--dir=reposity \
--output=repository/mocks \
--outpkg=mocks