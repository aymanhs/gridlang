/**
 * GridLang mode for Ace Editor
 * Provides syntax highlighting for GridLang language
 */

ace.define('ace/mode/gridlang_highlight_rules', function (require, exports, module) {
    const oop = require('ace/lib/oop');
    const TextHighlightRules = require('ace/mode/text_highlight_rules').TextHighlightRules;

    const GridLangHighlightRules = function () {
        this.$rules = {
            start: [
                {
                    token: 'comment',
                    regex: /#.*$/
                },
                {
                    token: 'string',
                    regex: '"(?:\\\\.|[^"\\\\])*"'
                },
                {
                    token: 'string',
                    regex: "'(?:\\\\.|[^'\\\\])*'"
                },
                {
                    token: 'keyword',
                    regex: '\\b(if|elif|elsif|else|for|while|func|var|return|break|continue|true|false|null|in|and|or|not)\\b'
                },
                {
                    token: 'support.function',
                    regex: '\\b(gfx|ui|input|file|time|rand|task|debug|search|math|hash|Counter|Chan|Stack|Queue|Deque|PriorityQueue|Set|Point|Map|print|assert|range|abs|sqrt|pow|floor|ceil|round|sin|cos|tan|min|max|sum|any|all|zip|iterate|divmod|to_base|ints|words|search|hash|clamp|lerp|sign|len|count|merge|diff|intersect|union|keys|values|str|int|bigint|float|bool|slice|split|join|upper|lower|trim|replace|startsWith|endsWith|contains|indexOf|repeat|rotate_3d|reversed|sorted|toBase|mod|gcd|lcm|digits)\\b'
                },
                {
                    token: 'constant.numeric',
                    regex: '\\b\\d+(?:L|\\.\\d+)?\\b'
                },
                {
                    token: 'constant.language',
                    regex: '\\b(true|false|null)\\b'
                },
                {
                    token: 'operator',
                    regex: '[{}()\[\],.;=<>+\\-*/%&|!?]'
                },
                {
                    token: 'text',
                    regex: '\\s+'
                },
                {
                    token: 'variable',
                    regex: '[a-zA-Z_]\\w*'
                }
            ]
        };
    };

    oop.inherits(GridLangHighlightRules, TextHighlightRules);

    exports.GridLangHighlightRules = GridLangHighlightRules;
});

ace.define('ace/mode/gridlang', function (require, exports, module) {
    const oop = require('ace/lib/oop');
    const TextMode = require('ace/mode/text').Mode;
    const GridLangHighlightRules = require('ace/mode/gridlang_highlight_rules').GridLangHighlightRules;

    const Mode = function () {
        this.HighlightRules = GridLangHighlightRules;
        this.lineCommentStart = "#";
    };

    oop.inherits(Mode, TextMode);

    (function () {
        this.createWorker = function (session) {
            return null;
        };
    }).call(Mode.prototype);

    exports.Mode = Mode;
});
