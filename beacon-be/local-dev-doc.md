If you see any 500 errors use `python manage.py runserver --nothreading`.

## Setting up VS Code linter and formatter
1. Install "EditorConfig for VS Code" extension 
2. Press Ctrl+shift+P and search for settings.json
3. Open settings.json file for either workspace of folder
4. Add the following to json's settings key (or create one): 
    ```
    {
		"[python]": {
			"editor.defaultFormatter": "ms-python.black-formatter",
		},
		"black-formatter.importStrategy": "fromEnvironment",
		"pylint.args": [
			"--rcfile=.pylintrc"
		],
		"pylint.importStrategy": "fromEnvironment",
		"flake8.args": [
			"--config=setup.cfg"
		],
		"flake8.importStrategy": "fromEnvironment",

		"mypy-type-checker.args": [
			"--config-file=setup.cfg"
		],
		"mypy-type-checker.importStrategy": "fromEnvironment",
		"editor.formatOnSave": true,
	}
    ```
5. VS Code lint and formatter settings are updated to use predefined format

## Setting up pre-commit
1. Activate your virtualenv
2. Run `pre-commit run --all-files` run pre-commit against all the files  and show any errors
3. Run `pre-commit install` to install the git hooks
4. Pre-commit is now installed and will throw errors if any file deviates from the format

### Creating an App
1. Create a folder with the app name in `apps`. For example: `poll`
2. Run `python manage.py startapp poll apps/poll` from the root directory of the project


## Important libraries
- [django-tenants](https://django-tenants.readthedocs.io/en/latest/)
- [djangorestframework-simplejwt](https://django-rest-framework-simplejwt.readthedocs.io/en/latest/)
- [django-debug-toolbar](https://django-debug-toolbar.readthedocs.io/en/stable/index.html)
- [django-silk](https://pypi.org/project/django-silk/)




# Project Structure

## Project Tree
```bash
.
├── apps
│   └── example_api # A django rest app
│       ├── api
│       │   ├── v1
│       │   │   ├── __init__.py
│       │   │   ├── serializers.py
│       │   │   ├── services.py
│       │   │   ├── tests.py
│       │   │   ├── urls.py
│       │   │   └── views.py
│       │   ├── v2
│       │   │   ├── __init__.py
│       │   │   ├── serializers.py
│       │   │   ├── services.py
│       │   │   ├── tests.py
│       │   │   ├── urls.py
│       │   │   └── views.py
│       │   └── __init__.py
│       ├── management
│       │   ├── commands
│       │   │   └── command.py
│       │   └── __init__.py
│       ├── migrations
│       │   └── __init__.py
│       ├── templates
│       ├── tests
│       ├── admin.py
│       ├── apps.py
│       ├── __init__.py
│       ├── models.py
│       ├── urls.py
│       ├── utils.py
│       └── views.py
├── common # An optional folder containing common "stuff" for the entire project
├── config
│   ├── settings
│   │   ├── __init__.py
│   │   ├── base.py
│   │   ├── local.py
│   │   └── production.py
│   ├── asgi.py
│   ├── __init__.py
│   ├── urls.py
│   └── wsgi.py
├── deployments
│   ├── django-project
│   │   └── Dockerfile
│   ├── nginx
│   │   ├── default.conf
│   │   └── Dockerfile
│   └── docker-compose.yml
├── docs
│   ├── CHANGELOG.md
│   ├── CONTRIBUTING.md
│   ├── deployment.md
│   ├── local-development.md
│   └── swagger.yaml
├── requirements
│   ├── common.txt
│   ├── development.txt
│   ├── local.txt
│   └── production.txt
├── static
├── entrypoint.sh
├── manage.py
├── pytest.ini
└── README.md

```

## Rationale
Each `app` should be designed in way to be plug-able, that is, dragged and dropped
into any other project and it’ll work independently.

### `apps`
* A mother-folder containing all apps for our project. Congruent to any JS-framework's `src` folder.
* An app can be a django template project, or an API.

### `core`
* Core app only contains utils, models etc which are shared by all other apps
* Ideally should not contain any views

### `api`
* We like to place all our API components into a package within a folder called
`api`. For example, in this repository it's the `example_api/api` folder. That allows us to isolate our API components in a consistent location. If
we were to put it in the root of our app, then we would end up with a huge list
of API-specific modules in the general area of the app.

### `api-versioning`
It might often be necessary to support multiple versions of an API throughout the lifetime of a project. Therefore, we're adding in support right from the start.

For different API versions, we're assuming the following will change:
- Serializers
- Views
- URLs
- Services

`model`s can be thought of as shared between versions. Therefore, migrating changes should be versioned carefully without breaking different versions of the API.

### `services`
* We’ll be writing business logic in services instead of anywhere else.

### `config`
* Contains project configuration files, including the primary URL file
* Contains settings split into `base`, `local`, and `production`.

### `deployments`
* Contains Docker, Docker-Compose and nginx specific files for deploying in different
environments

### `documentation`
* CHANGELOG.md to store changes (hopefully)
* deployment instructions
* local startup instructions and project structure expalination
* swagger.yaml for API documentation

## References
- [Two Scoops of Django by Daniel and Audrey Feldroy](https://www.feldroy.com/books/two-scoops-of-django-3-x)
- [Django Best Practices](https://django-best-practices.readthedocs.io/en/latest/index.html)
- [Cookiecutter Django](https://github.com/cookiecutter/cookiecutter-django)
- [HackSoft Django Style Guide](https://github.com/HackSoftware/Django-Styleguide)
- [Radoslav Georgiev - Django Structure for Scale and Longevity](https://www.youtube.com/watch?v=yG3ZdxBb1oo)